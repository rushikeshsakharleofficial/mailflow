<script lang="ts">
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import {
		Inbox, Star, Send, FileEdit, AlertCircle, Trash2,
		Archive, Tag, Settings, Plus, ChevronDown
	} from 'lucide-svelte';
	import { LogOut } from 'lucide-svelte';
	import { user, clearSession, loadStoredRefreshToken } from '$lib/stores/auth';
	import { disconnectWS } from '$lib/ws';

	async function logout() {
		const refreshToken = loadStoredRefreshToken();
		// pass refreshToken so backend can revoke it
		await fetch('/api/auth/logout', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ refreshToken: refreshToken ?? '' })
		}).catch(() => {});
		disconnectWS();
		clearSession();
		goto('/login');
	}
	import { accounts } from '$lib/stores/accounts';
	import { openCompose } from '$lib/stores/ui';
	import Avatar from './Avatar.svelte';
	import ProviderChip from './ProviderChip.svelte';

	type FolderItem = { name: string; label: string; icon: any; unread?: number };

	const folders: FolderItem[] = [
		{ name: 'INBOX', label: 'Inbox', icon: Inbox },
		{ name: 'Starred', label: 'Starred', icon: Star },
		{ name: 'Sent', label: 'Sent', icon: Send },
		{ name: 'Drafts', label: 'Drafts', icon: FileEdit },
		{ name: 'Junk', label: 'Junk', icon: AlertCircle },
		{ name: 'Trash', label: 'Trash', icon: Trash2 },
		{ name: 'Archive', label: 'Archive', icon: Archive }
	];

	$: currentFolder = $page.params.folder ?? 'INBOX';
</script>

<nav class="flex flex-col h-full bg-surface border-r border-separator select-none">
	<!-- Account switcher -->
	<div class="px-3 pt-4 pb-2 flex-shrink-0">
		<button
			class="flex items-center gap-2.5 w-full px-2 py-1.5 rounded-lg hover:bg-separator/40 transition-colors text-left"
		>
			<Avatar name={$user?.name ?? ''} size="sm" />
			<div class="flex-1 min-w-0">
				<div class="text-sm font-semibold text-text-primary truncate">{$user?.name}</div>
				<div class="text-xs text-text-secondary truncate">{$user?.email}</div>
			</div>
			<ChevronDown size={14} class="text-text-tertiary flex-shrink-0" />
		</button>
	</div>

	<!-- Compose button -->
	<div class="px-3 pb-3 flex-shrink-0">
		<button
			class="flex items-center justify-center gap-2 w-full py-2 bg-primary text-white text-sm font-semibold rounded-lg hover:bg-blue-600 transition-colors"
			on:click={() => openCompose()}
		>
			<Plus size={16} />
			Compose
		</button>
	</div>

	<div class="h-px bg-separator mx-3 flex-shrink-0"></div>

	<!-- Folders -->
	<div class="flex-1 overflow-y-auto py-2 px-2">
		<div class="mb-1">
			{#each folders as folder}
				<button
					class="flex items-center gap-2.5 w-full px-2 py-1.5 rounded-lg text-sm transition-colors text-left {currentFolder === folder.name ? 'bg-primary text-white' : 'text-text-primary hover:bg-separator/40'}"
					on:click={() => goto(`/inbox/${folder.name}`)}
				>
					<svelte:component this={folder.icon} size={16} />
					<span class="flex-1 truncate">{folder.label}</span>
				</button>
			{/each}
		</div>

		<!-- Accounts -->
		{#if $accounts.length}
			<div class="mt-3 pt-3 border-t border-separator/60">
				<p class="text-2xs font-semibold text-text-tertiary uppercase tracking-wide px-2 mb-1">Accounts</p>
				{#each $accounts as account}
					<div class="flex items-center gap-2 px-2 py-1.5 rounded-lg text-sm text-text-secondary">
						<span class="w-2 h-2 rounded-full bg-success flex-shrink-0"></span>
						<span class="truncate flex-1 text-xs">{account.email}</span>
						<ProviderChip provider={account.provider} small />
					</div>
				{/each}
			</div>
		{/if}

		<!-- Labels -->
		<div class="mt-3 pt-3 border-t border-separator/60">
			<p class="text-2xs font-semibold text-text-tertiary uppercase tracking-wide px-2 mb-1">Labels</p>
			{#each [{ name: 'Work', color: '#007AFF' }, { name: 'Personal', color: '#34C759' }, { name: 'Newsletter', color: '#FF9500' }] as label}
				<button class="flex items-center gap-2 w-full px-2 py-1.5 rounded-lg text-sm text-text-primary hover:bg-separator/40 transition-colors">
					<Tag size={14} style="color: {label.color}" />
					{label.name}
				</button>
			{/each}
			<button class="flex items-center gap-2 px-2 py-1.5 text-sm text-text-secondary hover:text-text-primary transition-colors">
				<Plus size={14} />
				Add Label
			</button>
		</div>
	</div>

	<!-- Settings & Logout -->
	<div class="flex-shrink-0 border-t border-separator p-2 flex flex-col gap-1">
		<button
			class="flex items-center gap-2 w-full px-2 py-1.5 rounded-lg text-sm text-text-secondary hover:bg-separator/40 transition-colors"
			on:click={() => goto('/settings/accounts')}
		>
			<Settings size={16} />
			Settings
		</button>
		<button
			class="flex items-center gap-2 w-full px-2 py-1.5 rounded-lg text-sm text-text-secondary hover:bg-red-50 hover:text-red-600 transition-colors"
			on:click={logout}
		>
			<LogOut size={16} />
			Sign out
		</button>
	</div>
</nav>
