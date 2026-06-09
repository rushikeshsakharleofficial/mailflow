import type { Account, Email, EmailListResponse, SendEmailPayload, User } from './types';
import toast from 'svelte-french-toast';
import { accessToken as accessTokenStore, clearSession } from './stores/auth';
import { get } from 'svelte/store';

const BASE = '/api';

const ACCESS_TOKEN_KEY = 'mf_token';
const REFRESH_TOKEN_KEY = 'mf_refresh_token';

/** Attempt a token refresh. Returns the new accessToken on success, null on failure. */
async function tryRefresh(): Promise<string | null> {
	const refreshToken =
		typeof localStorage !== 'undefined' ? localStorage.getItem(REFRESH_TOKEN_KEY) : null;
	if (!refreshToken) return null;

	try {
		const res = await fetch(BASE + '/auth/refresh', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			credentials: 'include',
			body: JSON.stringify({ refreshToken })
		});
		if (!res.ok) return null;
		const data: { accessToken: string } = await res.json();
		// Persist and update store
		if (typeof localStorage !== 'undefined') {
			localStorage.setItem(ACCESS_TOKEN_KEY, data.accessToken);
		}
		accessTokenStore.set(data.accessToken);
		return data.accessToken;
	} catch {
		return null;
	}
}

async function req<T>(
	method: string,
	path: string,
	body?: unknown,
	token?: string,
	_isRetry = false
): Promise<T> {
	const headers: Record<string, string> = { 'Content-Type': 'application/json' };

	// Prefer the in-memory store value; fall back to localStorage
	const stored =
		get(accessTokenStore) ??
		(typeof localStorage !== 'undefined'
			? localStorage.getItem(ACCESS_TOKEN_KEY)
			: null);
	const t = token ?? stored;
	if (t) headers['Authorization'] = `Bearer ${t}`;

	let res: Response;
	try {
		res = await fetch(BASE + path, {
			method,
			headers,
			credentials: 'include',
			body: body ? JSON.stringify(body) : undefined
		});
	} catch {
		toast.error('Network error — check your connection');
		throw new Error('Network error');
	}

	// Token refresh interceptor
	if (res.status === 401 && !_isRetry) {
		const newToken = await tryRefresh();
		if (newToken) {
			// Retry the original request once with the fresh token
			return req<T>(method, path, body, newToken, true);
		} else {
			// Refresh failed — clear session and redirect to login
			clearSession();
			if (typeof window !== 'undefined') {
				window.location.href = '/login';
			}
			throw new Error('Session expired');
		}
	}

	if (!res.ok) {
		const err = await res.json().catch(() => ({ message: res.statusText }));
		throw new Error(err.message ?? err.error ?? 'Request failed');
	}
	if (res.status === 204) return undefined as T;
	return res.json();
}

// Auth
export const authAPI = {
	register: (email: string, name: string, password: string) =>
		req<{ accessToken: string; refreshToken?: string }>('POST', '/auth/register', { email, name, password }),
	login: (email: string, password: string) =>
		req<{ accessToken: string; refreshToken?: string }>('POST', '/auth/login', { email, password }),
	logout: () => req<void>('POST', '/auth/logout'),
	refresh: (refreshToken: string) =>
		req<{ accessToken: string }>('POST', '/auth/refresh', { refreshToken }),
	me: () => req<User>('GET', '/auth/me'),
	googleURL: () => req<{ url: string }>('GET', '/auth/google/url'),
	outlookURL: () => req<{ url: string }>('GET', '/auth/outlook/url'),
	zohoURL: () => req<{ url: string }>('GET', '/auth/zoho/url')
};

// Accounts
export const accountsAPI = {
	list: () => req<Account[]>('GET', '/accounts'),
	addSMTP: (config: {
		email: string;
		displayName?: string;
		imapHost: string;
		imapPort: number;
		imapTls: boolean;
		smtpHost: string;
		smtpPort: number;
		smtpTls: boolean;
		username: string;
		password: string;
	}) => req<{ id: string }>('POST', '/accounts/smtp', config),
	delete: (id: string) => req<void>('DELETE', `/accounts/${id}`)
};

// Emails
export const emailsAPI = {
	list: (folder: string, params?: {
		accountId?: string;
		page?: number;
		unread?: boolean;
		starred?: boolean;
	}) => {
		const sp = new URLSearchParams({ folder });
		if (params?.accountId) sp.set('account_id', params.accountId);
		if (params?.page) sp.set('page', String(params.page));
		if (params?.unread) sp.set('unread', 'true');
		if (params?.starred) sp.set('starred', 'true');
		return req<EmailListResponse>('GET', `/emails?${sp}`);
	},
	get: (id: string) => req<Email>('GET', `/emails/${id}`),
	send: (payload: SendEmailPayload) => req<void>('POST', '/emails/send', payload),
	markRead: (id: string, read: boolean) => req<void>('PUT', `/emails/${id}/read`, { read }),
	star: (id: string, starred: boolean) => req<void>('PUT', `/emails/${id}/star`, { starred }),
	delete: (id: string) => req<void>('DELETE', `/emails/${id}`),
	search: (q: string) => req<{ emails: Email[] }>('GET', `/search?q=${encodeURIComponent(q)}`)
};
