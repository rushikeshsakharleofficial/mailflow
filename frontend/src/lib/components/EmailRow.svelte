<script lang="ts">
	import type { Email } from '$lib/types';
	import Avatar from './Avatar.svelte';
	import ProviderChip from './ProviderChip.svelte';
	import { Star } from 'lucide-svelte';
	import { createEventDispatcher } from 'svelte';
	import { accounts } from '$lib/stores/accounts';

	export let email: Email;
	export let selected = false;

	const dispatch = createEventDispatcher<{ select: Email; star: { id: string; starred: boolean } }>();

	function fmt(dateStr?: string) {
		if (!dateStr) return '';
		const d = new Date(dateStr);
		const now = new Date();
		if (d.toDateString() === now.toDateString()) {
			return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
		}
		const diff = (now.getTime() - d.getTime()) / 86400000;
		if (diff < 7) return d.toLocaleDateString([], { weekday: 'short' });
		return d.toLocaleDateString([], { month: 'short', day: 'numeric' });
	}

	$: provider = $accounts.find((a) => a.id === email.accountId)?.provider ?? 'smtp';
</script>

<!-- svelte-ignore a11y-click-events-have-key-events a11y-no-static-element-interactions -->
<div
	class="group flex items-start gap-3 px-4 py-3 cursor-pointer border-l-[3px] relative {selected ? 'bg-primary-tint border-primary' : 'border-transparent hover:bg-surface'}"
	on:click={() => dispatch('select', email)}
	role="button"
	tabindex="0"
	on:keydown={(e) => e.key === 'Enter' && dispatch('select', email)}
>
	<!-- Unread dot -->
	<div class="flex-shrink-0 pt-1 w-4 flex justify-center">
		{#if !email.isRead}
			<span class="w-2 h-2 rounded-full bg-primary flex-shrink-0"></span>
		{/if}
	</div>

	<!-- Avatar -->
	<Avatar name={email.fromName || email.fromAddress} size="sm" />

	<!-- Content -->
	<div class="flex-1 min-w-0">
		<div class="flex items-center justify-between gap-2">
			<span
				class="text-sm truncate"
				class:font-semibold={!email.isRead}
				class:text-text-primary={!email.isRead}
				class:font-normal={email.isRead}
				class:text-text-secondary={email.isRead}
			>
				{email.fromName || email.fromAddress}
			</span>
			<span class="text-2xs text-text-tertiary flex-shrink-0">{fmt(email.sentAt)}</span>
		</div>

		<div
			class="text-sm truncate mt-0.5"
			class:font-semibold={!email.isRead}
			class:text-text-primary={!email.isRead}
			class:text-text-secondary={email.isRead}
		>
			{email.subject || '(no subject)'}
		</div>

		<div class="flex items-center gap-1.5 mt-0.5">
			<span class="text-xs text-text-tertiary truncate">{email.preview}</span>
		</div>

		<div class="flex items-center gap-1.5 mt-1">
			<ProviderChip {provider} small />
			{#each (email.labels ?? []) as label}
				<span class="text-2xs bg-surface text-text-secondary px-1.5 py-0.5 rounded-full">{label}</span>
			{/each}
		</div>
	</div>

	<!-- Star -->
	<button
		class="flex-shrink-0 opacity-0 group-hover:opacity-100 transition-opacity p-0.5 rounded"
		class:opacity-100={email.isStarred}
		on:click|stopPropagation={() => dispatch('star', { id: email.id, starred: !email.isStarred })}
		aria-label="Star"
	>
		<Star
			size={14}
			class={email.isStarred ? 'fill-warning text-warning' : 'text-text-tertiary'}
		/>
	</button>
</div>
