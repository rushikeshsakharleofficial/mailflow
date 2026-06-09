<script lang="ts">
	import { Search, X } from 'lucide-svelte';
	import { searchQuery } from '$lib/stores/ui';
	import { emailsAPI } from '$lib/api';
	import type { Email } from '$lib/types';
	import { goto } from '$app/navigation';

	let query = '';
	let results: Email[] = [];
	let open = false;
	let timer: ReturnType<typeof setTimeout>;

	$: if (query.length > 1) {
		clearTimeout(timer);
		timer = setTimeout(async () => {
			const res = await emailsAPI.search(query).catch(() => ({ emails: [] }));
			results = res.emails;
			open = true;
		}, 300);
	} else {
		results = [];
		open = false;
	}
</script>

<div class="relative w-full max-w-sm">
	<div class="flex items-center gap-2 bg-surface rounded-full px-3 py-1.5">
		<Search size={14} class="text-text-tertiary flex-shrink-0" />
		<input
			type="text"
			placeholder="Search"
			class="flex-1 bg-transparent text-sm text-text-primary placeholder-text-tertiary outline-none"
			bind:value={query}
			on:focus={() => { if (results.length) open = true; }}
			on:blur={() => setTimeout(() => (open = false), 150)}
		/>
		{#if query}
			<button on:click={() => { query = ''; open = false; }}>
				<X size={13} class="text-text-tertiary" />
			</button>
		{/if}
	</div>

	{#if open && results.length}
		<div class="absolute top-full mt-1 left-0 right-0 bg-white rounded-xl shadow-modal border border-separator z-50 overflow-hidden">
			{#each results.slice(0, 8) as email}
				<button
					class="flex items-start gap-3 w-full px-4 py-2.5 hover:bg-surface text-left border-b border-separator/50 last:border-0"
					on:click={() => goto(`/inbox/${email.folder}?id=${email.id}`)}
				>
					<div class="flex-1 min-w-0">
						<p class="text-sm font-medium text-text-primary truncate">{email.subject}</p>
						<p class="text-xs text-text-secondary truncate">{email.fromName} — {email.preview}</p>
					</div>
				</button>
			{/each}
		</div>
	{/if}
</div>
