<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/stores';
	import { Toaster } from 'svelte-french-toast';
	import { authAPI } from '$lib/api';
	import { setSession, clearSession, loadStoredToken, loadStoredRefreshToken } from '$lib/stores/auth';
	import { loadAccounts } from '$lib/stores/accounts';
	import { connectWS } from '$lib/ws';
	import { composeOpen } from '$lib/stores/ui';
	import ComposeModal from '$lib/components/ComposeModal.svelte';

	const PUBLIC_ROUTES = ['/login'];

	onMount(async () => {
		const token = loadStoredToken();
		if (!token) {
			if (!PUBLIC_ROUTES.includes($page.url.pathname)) goto('/login');
			return;
		}
		try {
			const userData = await authAPI.me();
			setSession(token, userData);
			await loadAccounts();
			connectWS(token);
			if ($page.url.pathname === '/login') goto('/inbox/INBOX');
		} catch {
			clearSession();
			goto('/login');
		}
	});
</script>

<Toaster position="top-right" />

{#if $composeOpen}
	<ComposeModal />
{/if}

<slot />
