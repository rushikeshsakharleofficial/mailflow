import { writable } from 'svelte/store';
import type { Account } from '$lib/types';
import { accountsAPI } from '$lib/api';

export const accounts = writable<Account[]>([]);
export const accountsLoading = writable(false);

export async function loadAccounts() {
	accountsLoading.set(true);
	try {
		const list = await accountsAPI.list();
		accounts.set(list);
	} catch (e) {
		console.error('Failed to load accounts', e);
		accounts.set([]);
	} finally {
		accountsLoading.set(false);
	}
}
