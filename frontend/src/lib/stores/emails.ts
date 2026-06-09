import { writable } from 'svelte/store';
import type { Email } from '$lib/types';

export const emails = writable<Email[]>([]);
export const selectedEmail = writable<Email | null>(null);
export const emailsLoading = writable(false);
export const emailsTotal = writable(0);
export const currentPage = writable(1);

export function updateEmailInList(id: string, patch: Partial<Email>) {
	emails.update((list) =>
		list.map((e) => (e.id === id ? { ...e, ...patch } : e))
	);
	selectedEmail.update((e) => (e?.id === id ? { ...e, ...patch } : e));
}

export function removeEmailFromList(id: string) {
	emails.update((list) => list.filter((e) => e.id !== id));
	selectedEmail.update((e) => (e?.id === id ? null : e));
}

export function prependEmail(email: Email) {
	emails.update((list) => [email, ...list]);
}
