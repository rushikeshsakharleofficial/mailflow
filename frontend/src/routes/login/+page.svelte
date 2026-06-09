<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/stores';
	import { authAPI } from '$lib/api';
	import { setSession, loadStoredToken } from '$lib/stores/auth';
	import { loadAccounts } from '$lib/stores/accounts';
	import { connectWS } from '$lib/ws';
	import toast from 'svelte-french-toast';

	let email = '';
	let password = '';
	let name = '';
	let mode: 'login' | 'register' | 'smtp' = 'login';
	let loading = false;

	// Handle OAuth token redirect
	onMount(async () => {
		const token = $page.url.searchParams.get('token');
		if (token) {
			try {
				const userData = await authAPI.me();
				setSession(token, userData);
				await loadAccounts();
				connectWS(token);
				goto('/inbox/INBOX');
			} catch {
				toast.error('Authentication failed');
			}
		}
	});

	async function handleSubmit() {
		loading = true;
		try {
			let res: { accessToken: string; refreshToken?: string };
			if (mode === 'register') {
				res = await authAPI.register(email, name, password);
			} else {
				res = await authAPI.login(email, password);
			}
			const userData = await authAPI.me();
			setSession(res.accessToken, userData, res.refreshToken);
			await loadAccounts();
			connectWS(res.accessToken);
			goto('/inbox/INBOX');
		} catch (e: any) {
			toast.error(e.message ?? 'Authentication failed');
		} finally {
			loading = false;
		}
	}

	async function oauthLogin(provider: 'google' | 'outlook' | 'zoho') {
		try {
			let res: { url: string };
			if (provider === 'google') res = await authAPI.googleURL();
			else if (provider === 'outlook') res = await authAPI.outlookURL();
			else res = await authAPI.zohoURL();
			window.location.href = res.url;
		} catch (e: any) {
			toast.error(`${provider} login unavailable — OAuth not configured`);
		}
	}
</script>

<div class="min-h-screen bg-white flex flex-col items-center justify-center px-4"
	style="background: radial-gradient(ellipse at 50% 40%, #EBF5FF 0%, #FFFFFF 60%)">

	<div class="w-full max-w-sm bg-white rounded-2xl shadow-modal p-8 border border-separator/60">
		<!-- Logo -->
		<div class="flex flex-col items-center mb-6">
			<div class="w-12 h-12 bg-primary rounded-2xl flex items-center justify-center mb-3 shadow-sm">
				<svg width="26" height="26" viewBox="0 0 20 20" fill="none">
					<path d="M3 6.5L10 11L17 6.5" stroke="white" stroke-width="1.5" stroke-linecap="round"/>
					<path d="M3 6.5V14.5H17V6.5" stroke="white" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
				</svg>
			</div>
			<h1 class="text-xl font-bold text-text-primary">MailFlow</h1>
			<p class="text-sm text-text-secondary mt-1">
				{mode === 'register' ? 'Create your account' : 'Sign in to your inbox'}
			</p>
		</div>

		{#if mode !== 'smtp'}
			<!-- OAuth buttons -->
			<div class="flex flex-col gap-2.5 mb-4">
				<button
					class="flex items-center gap-3 w-full px-4 py-2.5 border border-separator rounded-xl text-sm font-medium text-text-primary hover:bg-surface transition-colors"
					on:click={() => oauthLogin('google')}
				>
					<svg class="w-4 h-4 flex-shrink-0" viewBox="0 0 24 24"><path fill="#EA4335" d="M5.266 9.765A7.077 7.077 0 0 1 12 4.909c1.69 0 3.218.6 4.418 1.582L19.91 3C17.782 1.145 15.055 0 12 0 7.27 0 3.198 2.698 1.24 6.65l4.026 3.115z"/><path fill="#34A853" d="M16.04 18.013c-1.09.703-2.474 1.078-4.04 1.078a7.077 7.077 0 0 1-6.723-4.823l-4.04 3.067A11.965 11.965 0 0 0 12 24c2.933 0 5.735-1.043 7.834-3l-3.793-2.987z"/><path fill="#4A90E2" d="M19.834 21c2.195-2.048 3.62-5.096 3.62-9 0-.71-.109-1.473-.272-2.182H12v4.637h6.436c-.317 1.559-1.17 2.766-2.395 3.558L19.834 21z"/><path fill="#FBBC05" d="M5.277 14.268A7.12 7.12 0 0 1 4.909 12c0-.782.125-1.533.357-2.235L1.24 6.65A11.934 11.934 0 0 0 0 12c0 1.92.445 3.73 1.24 5.35l4.037-3.082z"/></svg>
					Continue with Google
				</button>
				<button
					class="flex items-center gap-3 w-full px-4 py-2.5 border border-separator rounded-xl text-sm font-medium text-text-primary hover:bg-surface transition-colors"
					on:click={() => oauthLogin('outlook')}
				>
					<svg class="w-4 h-4 flex-shrink-0" viewBox="0 0 23 23"><path fill="#f35325" d="M1 1h10v10H1z"/><path fill="#81bc06" d="M12 1h10v10H12z"/><path fill="#05a6f0" d="M1 12h10v10H1z"/><path fill="#ffba08" d="M12 12h10v10H12z"/></svg>
					Continue with Microsoft
				</button>
				<button
					class="flex items-center gap-3 w-full px-4 py-2.5 border border-separator rounded-xl text-sm font-medium text-text-primary hover:bg-surface transition-colors"
					on:click={() => oauthLogin('zoho')}
				>
					<span class="w-4 h-4 flex-shrink-0 text-xs font-bold text-orange-500">Z</span>
					Continue with Zoho Mail
				</button>
			</div>

			<div class="flex items-center gap-3 mb-4">
				<div class="flex-1 h-px bg-separator"></div>
				<span class="text-xs text-text-tertiary">or</span>
				<div class="flex-1 h-px bg-separator"></div>
			</div>
		{/if}

		<!-- Email/password form -->
		<form on:submit|preventDefault={handleSubmit} class="flex flex-col gap-3">
			{#if mode === 'register'}
				<input
					type="text"
					placeholder="Full name"
					class="w-full px-3 py-2.5 bg-surface rounded-xl text-sm outline-none focus:ring-2 focus:ring-primary/30 transition-all"
					bind:value={name}
					required
				/>
			{/if}
			<input
				type="email"
				placeholder="Email address"
				class="w-full px-3 py-2.5 bg-surface rounded-xl text-sm outline-none focus:ring-2 focus:ring-primary/30 transition-all"
				bind:value={email}
				required
			/>
			<input
				type="password"
				placeholder="Password"
				class="w-full px-3 py-2.5 bg-surface rounded-xl text-sm outline-none focus:ring-2 focus:ring-primary/30 transition-all"
				bind:value={password}
				required
			/>
			<button
				type="submit"
				disabled={loading}
				class="w-full py-2.5 bg-primary text-white text-sm font-semibold rounded-xl hover:bg-blue-600 transition-colors disabled:opacity-60"
			>
				{loading ? 'Loading…' : mode === 'register' ? 'Create account' : 'Sign in'}
			</button>
		</form>

		<button
			class="w-full mt-2.5 py-2 border border-separator rounded-xl text-sm text-text-secondary hover:bg-surface transition-colors"
			on:click={() => (mode = mode === 'smtp' ? 'login' : 'smtp')}
		>
			{mode === 'smtp' ? '← Back' : '✉ Add Local / Custom SMTP'}
		</button>

		<p class="text-xs text-text-tertiary text-center mt-4">
			By continuing you agree to our Terms &amp; Privacy Policy
		</p>
	</div>

	<p class="mt-4 text-sm text-text-secondary">
		{mode === 'register' ? 'Already have an account?' : 'New to MailFlow?'}
		<button
			class="text-primary hover:underline"
			on:click={() => (mode = mode === 'register' ? 'login' : 'register')}
		>
			{mode === 'register' ? 'Sign in' : 'Create account'}
		</button>
	</p>
</div>
