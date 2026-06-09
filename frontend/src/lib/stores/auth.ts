import { writable, derived } from 'svelte/store';
import type { User } from '$lib/types';

export const user = writable<User | null>(null);
export const accessToken = writable<string | null>(null);
export const isAuthenticated = derived(accessToken, ($t) => !!$t);

const ACCESS_TOKEN_KEY = 'mf_token';
const REFRESH_TOKEN_KEY = 'mf_refresh_token';

export function setSession(token: string, userData: User, refreshToken?: string) {
	accessToken.set(token);
	user.set(userData);
	if (typeof localStorage !== 'undefined') {
		localStorage.setItem(ACCESS_TOKEN_KEY, token);
		if (refreshToken) {
			localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken);
		}
	}
}

export function clearSession() {
	accessToken.set(null);
	user.set(null);
	if (typeof localStorage !== 'undefined') {
		localStorage.removeItem(ACCESS_TOKEN_KEY);
		localStorage.removeItem(REFRESH_TOKEN_KEY);
	}
}

export function loadStoredToken(): string | null {
	if (typeof localStorage === 'undefined') return null;
	// Support both old key ('access_token') and new key ('mf_token') for backwards compat
	return localStorage.getItem(ACCESS_TOKEN_KEY) ?? localStorage.getItem('access_token');
}

export function loadStoredRefreshToken(): string | null {
	if (typeof localStorage === 'undefined') return null;
	return localStorage.getItem(REFRESH_TOKEN_KEY);
}
