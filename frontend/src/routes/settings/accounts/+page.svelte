<script lang="ts">
	import { goto } from '$app/navigation';
	import { accounts, loadAccounts } from '$lib/stores/accounts';
	import { accountsAPI } from '$lib/api';
	import type { Account } from '$lib/types';
	import ProviderChip from '$lib/components/ProviderChip.svelte';
	import { Plus, Trash2, RefreshCw, ArrowLeft } from 'lucide-svelte';
	import toast from 'svelte-french-toast';

	let showAddSMTP = false;
	let smtpForm = {
		email: '', displayName: '',
		imapHost: '', imapPort: 993, imapTls: true,
		smtpHost: '', smtpPort: 587, smtpTls: true,
		username: '', password: ''
	};
	let addingSmtp = false;

	const navItems = [
		{ label: 'General', path: '/settings/general' },
		{ label: 'Accounts', path: '/settings/accounts', active: true },
		{ label: 'Notifications', path: '/settings/notifications' },
		{ label: 'Appearance', path: '/settings' },
		{ label: 'Filters & Rules', path: '/settings' },
		{ label: 'Security', path: '/settings' },
		{ label: 'About', path: '/settings' }
	];

	async function deleteAccount(acc: Account) {
		if (!confirm(`Remove ${acc.email}?`)) return;
		try {
			await accountsAPI.delete(acc.id);
			await loadAccounts();
			toast.success('Account removed');
		} catch {
			toast.error('Failed to remove account');
		}
	}

	async function addSMTP() {
		addingSmtp = true;
		try {
			await accountsAPI.addSMTP(smtpForm);
			await loadAccounts();
			smtpForm = { email: '', displayName: '', imapHost: '', imapPort: 993, imapTls: true, smtpHost: '', smtpPort: 587, smtpTls: true, username: '', password: '' };
			showAddSMTP = false;
			toast.success('SMTP account added');
		} catch (e: any) {
			toast.error(e.message ?? 'Failed to add account');
		} finally {
			addingSmtp = false;
		}
	}

	function providerLabel(p: string) {
		return { google: 'Gmail', outlook: 'Outlook', zoho: 'Zoho', smtp: 'Local SMTP' }[p] ?? p;
	}
</script>

<div class="flex h-screen overflow-hidden bg-white">
	<!-- Settings sidebar -->
	<nav class="w-52 flex-shrink-0 bg-surface border-r border-separator flex flex-col">
		<div class="px-4 pt-5 pb-3 flex items-center gap-2">
			<button on:click={() => goto('/inbox/INBOX')} class="p-1 rounded hover:bg-separator/60">
				<ArrowLeft size={16} class="text-text-secondary" />
			</button>
			<h2 class="text-title font-semibold text-text-primary">Settings</h2>
		</div>
		<div class="px-2 flex-1">
			{#each navItems as item}
				<button
					class="flex items-center w-full px-3 py-2 rounded-lg text-sm transition-colors text-left mb-0.5 {item.active ? 'bg-primary text-white' : 'text-text-primary hover:bg-separator/40'}"
					on:click={() => goto(item.path)}
				>
					{item.label}
				</button>
			{/each}
		</div>
	</nav>

	<!-- Main content -->
	<div class="flex-1 overflow-y-auto p-8">
		<h1 class="text-title font-semibold text-text-primary mb-1">Accounts</h1>
		<p class="text-sm text-text-secondary mb-6">Manage your connected email accounts</p>

		<!-- Account cards -->
		<div class="flex flex-col gap-3 mb-6">
			{#each $accounts as account (account.id)}
				<div class="flex items-center gap-4 p-4 bg-white border border-separator rounded-xl shadow-card">
					<div class="flex items-center gap-3 flex-1 min-w-0">
						<div class="w-8 h-8 rounded-full bg-surface flex items-center justify-center text-sm font-semibold text-text-secondary flex-shrink-0">
							{(account.email?.[0] ?? '?').toUpperCase()}
						</div>
						<div class="min-w-0">
							<div class="flex items-center gap-2">
								<span class="text-sm font-semibold text-text-primary truncate">{account.email}</span>
								<ProviderChip provider={account.provider} small />
							</div>
							<div class="flex items-center gap-1.5 mt-0.5">
								<span class="w-2 h-2 rounded-full bg-success flex-shrink-0"></span>
								<span class="text-xs text-text-secondary">
									Connected
									{#if account.lastSyncedAt}
										· Synced {new Date(account.lastSyncedAt).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
									{/if}
								</span>
							</div>
							{#if account.imapHost}
								<p class="text-xs text-text-tertiary mt-0.5">IMAP: {account.imapHost}:{account.imapPort} · SMTP: {account.smtpHost}:{account.smtpPort}</p>
							{/if}
						</div>
					</div>
					<div class="flex items-center gap-1.5 flex-shrink-0">
						<button class="p-1.5 rounded-lg hover:bg-surface transition-colors" title="Re-sync">
							<RefreshCw size={14} class="text-text-secondary" />
						</button>
						<button
							class="p-1.5 rounded-lg hover:bg-surface transition-colors"
							on:click={() => deleteAccount(account)}
							title="Remove"
						>
							<Trash2 size={14} class="text-danger" />
						</button>
					</div>
				</div>
			{/each}

			{#if !$accounts.length}
				<p class="text-sm text-text-tertiary">No accounts connected yet.</p>
			{/if}
		</div>

		<!-- Add account -->
		{#if !showAddSMTP}
			<button
				class="flex items-center justify-center gap-2 w-full py-3 border border-dashed border-primary/40 rounded-xl text-sm text-primary hover:bg-primary-tint transition-colors"
				on:click={() => (showAddSMTP = true)}
			>
				<Plus size={16} />
				Add Account
			</button>
		{:else}
			<div class="border border-separator rounded-xl p-5">
				<h3 class="text-base font-semibold text-text-primary mb-4">Add Local / Custom SMTP</h3>
				<div class="grid grid-cols-2 gap-3">
					<div class="col-span-2">
						<label for="smtpEmail" class="text-xs text-text-secondary mb-1 block">Email address</label>
						<input id="smtpEmail" type="email" bind:value={smtpForm.email} class="w-full px-3 py-2 bg-surface rounded-lg text-sm outline-none focus:ring-2 focus:ring-primary/30" placeholder="you@example.com" />
					</div>
					<div>
						<label for="smtpImapHost" class="text-xs text-text-secondary mb-1 block">IMAP Host</label>
						<input id="smtpImapHost" type="text" bind:value={smtpForm.imapHost} class="w-full px-3 py-2 bg-surface rounded-lg text-sm outline-none focus:ring-2 focus:ring-primary/30" placeholder="imap.example.com" />
					</div>
					<div>
						<label for="smtpImapPort" class="text-xs text-text-secondary mb-1 block">IMAP Port</label>
						<input id="smtpImapPort" type="number" bind:value={smtpForm.imapPort} class="w-full px-3 py-2 bg-surface rounded-lg text-sm outline-none focus:ring-2 focus:ring-primary/30" />
					</div>
					<div>
						<label for="smtpSmtpHost" class="text-xs text-text-secondary mb-1 block">SMTP Host</label>
						<input id="smtpSmtpHost" type="text" bind:value={smtpForm.smtpHost} class="w-full px-3 py-2 bg-surface rounded-lg text-sm outline-none focus:ring-2 focus:ring-primary/30" placeholder="smtp.example.com" />
					</div>
					<div>
						<label for="smtpSmtpPort" class="text-xs text-text-secondary mb-1 block">SMTP Port</label>
						<input id="smtpSmtpPort" type="number" bind:value={smtpForm.smtpPort} class="w-full px-3 py-2 bg-surface rounded-lg text-sm outline-none focus:ring-2 focus:ring-primary/30" />
					</div>
					<div>
						<label for="smtpUsername" class="text-xs text-text-secondary mb-1 block">Username</label>
						<input id="smtpUsername" type="text" bind:value={smtpForm.username} class="w-full px-3 py-2 bg-surface rounded-lg text-sm outline-none focus:ring-2 focus:ring-primary/30" />
					</div>
					<div>
						<label for="smtpPassword" class="text-xs text-text-secondary mb-1 block">Password</label>
						<input id="smtpPassword" type="password" bind:value={smtpForm.password} class="w-full px-3 py-2 bg-surface rounded-lg text-sm outline-none focus:ring-2 focus:ring-primary/30" />
					</div>
				</div>
				<div class="flex gap-2 mt-4">
					<button
						class="px-4 py-2 bg-primary text-white text-sm font-semibold rounded-lg hover:bg-blue-600 transition-colors disabled:opacity-60"
						disabled={addingSmtp}
						on:click={addSMTP}
					>
						{addingSmtp ? 'Adding…' : 'Add Account'}
					</button>
					<button
						class="px-4 py-2 border border-separator rounded-lg text-sm text-text-secondary hover:bg-surface transition-colors"
						on:click={() => { smtpForm = { email: '', displayName: '', imapHost: '', imapPort: 993, imapTls: true, smtpHost: '', smtpPort: 587, smtpTls: true, username: '', password: '' }; showAddSMTP = false; }}
					>
						Cancel
					</button>
				</div>
			</div>
		{/if}

		<!-- Sync settings -->
		<div class="mt-8">
			<h3 class="text-base font-semibold text-text-primary mb-3">Sync Settings</h3>
			<div class="bg-white border border-separator rounded-xl overflow-hidden">
				<div class="flex items-center justify-between px-4 py-3 border-b border-separator/60">
					<span class="text-sm text-text-primary">Sync frequency</span>
					<select class="text-sm text-text-secondary bg-transparent outline-none">
						<option>Real-time (IMAP IDLE)</option>
						<option>Every 5 minutes</option>
						<option>Every 15 minutes</option>
						<option>Manual only</option>
					</select>
				</div>
				<div class="flex items-center justify-between px-4 py-3 border-b border-separator/60">
					<span class="text-sm text-text-primary">Sync period</span>
					<select class="text-sm text-text-secondary bg-transparent outline-none">
						<option>Last 30 days</option>
						<option>Last 3 months</option>
						<option>Last year</option>
						<option>All time</option>
					</select>
				</div>
				<div class="flex items-center justify-between px-4 py-3">
					<span class="text-sm text-text-primary">Sync contacts</span>
					<button class="w-10 h-6 bg-primary rounded-full relative transition-colors">
						<span class="absolute right-1 top-1 w-4 h-4 bg-white rounded-full shadow-sm"></span>
					</button>
				</div>
			</div>
		</div>
	</div>
</div>
