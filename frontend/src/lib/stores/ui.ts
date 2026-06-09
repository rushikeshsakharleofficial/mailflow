import { writable } from 'svelte/store';
import type { Email } from '$lib/types';

export const composeOpen = writable(false);
export const composeReply = writable<Email | null>(null);
export const sidebarOpen = writable(true);
export const searchQuery = writable('');
export const searchOpen = writable(false);

export function openCompose(replyTo?: Email) {
	composeReply.set(replyTo ?? null);
	composeOpen.set(true);
}

export function closeCompose() {
	composeOpen.set(false);
	composeReply.set(null);
}
