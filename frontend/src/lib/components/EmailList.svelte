<script lang="ts">
	import type { Email } from '$lib/types';
	import EmailRow from './EmailRow.svelte';
	import { Loader2 } from 'lucide-svelte';
	import { createEventDispatcher } from 'svelte';

	export let emails: Email[] = [];
	export let loading = false;
	export let selectedId: string | null = null;
	export let folder = 'INBOX';
	export let unreadCount = 0;

	const dispatch = createEventDispatcher<{
		select: Email;
		star: { id: string; starred: boolean };
		loadMore: void;
	}>();

	type FilterTab = 'all' | 'unread' | 'starred' | 'attachments';
	let filter: FilterTab = 'all';

	$: folderLabel = folder === 'INBOX' ? 'Inbox'
		: folder === 'Sent' ? 'Sent'
		: folder === 'Drafts' ? 'Drafts'
		: folder === 'Trash' ? 'Trash'
		: folder;

	$: filtered = emails.filter((e) => {
		if (filter === 'unread') return !e.isRead;
		if (filter === 'starred') return e.isStarred;
		if (filter === 'attachments') return e.attachments?.length > 0;
		return true;
	});
</script>

<div class="flex flex-col h-full">
	<!-- Header -->
	<div class="flex items-center justify-between px-4 pt-4 pb-2 flex-shrink-0">
		<h2 class="text-title font-semibold text-text-primary">{folderLabel}</h2>
		{#if unreadCount > 0}
			<span class="text-xs bg-primary text-white px-2 py-0.5 rounded-full font-medium">
				{unreadCount}
			</span>
		{/if}
	</div>

	<!-- Filter tabs -->
	<div class="flex gap-1 px-4 pb-2 flex-shrink-0">
		{#each ['all', 'unread', 'starred', 'attachments'] as tab}
			<button
				class="text-xs px-3 py-1 rounded-full transition-colors"
				class:bg-primary={filter === tab}
				class:text-white={filter === tab}
				class:bg-surface={filter !== tab}
				class:text-text-secondary={filter !== tab}
				on:click={() => (filter = tab)}
			>
				{tab === 'all' ? 'All' : tab === 'unread' ? 'Unread' : tab === 'starred' ? 'Starred' : 'Files'}
			</button>
		{/each}
	</div>

	<!-- Separator -->
	<div class="h-px bg-separator flex-shrink-0 mx-4"></div>

	<!-- List -->
	<div class="flex-1 overflow-y-auto" role="list">
		{#if loading && !emails.length}
			<div class="flex items-center justify-center h-32">
				<Loader2 size={20} class="animate-spin text-text-tertiary" />
			</div>
		{:else if !filtered.length}
			<div class="flex flex-col items-center justify-center h-32 text-text-tertiary">
				<span class="text-3xl mb-2">📭</span>
				<span class="text-sm">No messages here</span>
			</div>
		{:else}
			{#each filtered as email (email.id)}
				<div class="border-b border-separator/50" role="listitem">
					<EmailRow
						{email}
						selected={email.id === selectedId}
						on:select={(e) => dispatch('select', e.detail)}
						on:star={(e) => dispatch('star', e.detail)}
					/>
				</div>
			{/each}
		{/if}
	</div>
</div>
