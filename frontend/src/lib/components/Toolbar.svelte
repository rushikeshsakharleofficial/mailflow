<script lang="ts">
	import { goto } from '$app/navigation';
	import { Menu, Search, PenSquare } from 'lucide-svelte';
	import { sidebarOpen, searchOpen, openCompose } from '$lib/stores/ui';
	import { user } from '$lib/stores/auth';
	import Avatar from './Avatar.svelte';
	import SearchBar from './SearchBar.svelte';

	let searchExpanded = false;
</script>

<header
	class="flex items-center gap-3 px-4 border-b border-separator flex-shrink-0"
	style="height: var(--toolbar-height); background: rgba(255,255,255,0.85); backdrop-filter: blur(8px);"
>
	<!-- Toggle sidebar -->
	<button
		class="p-1.5 rounded hover:bg-surface transition-colors flex-shrink-0"
		on:click={() => sidebarOpen.update((v) => !v)}
		aria-label="Toggle sidebar"
	>
		<Menu size={18} class="text-text-secondary" />
	</button>

	<!-- Logo -->
	<div class="flex items-center gap-1.5 flex-shrink-0">
		<svg width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">
			<rect width="20" height="20" rx="5" fill="#007AFF" />
			<path d="M3 6.5L10 11L17 6.5" stroke="white" stroke-width="1.5" stroke-linecap="round" />
			<path d="M3 6.5V14.5H17V6.5" stroke="white" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
		</svg>
		<span class="font-semibold text-text-primary text-base">MailFlow</span>
	</div>

	<!-- Search -->
	<div class="flex-1 flex justify-center px-4">
		<SearchBar />
	</div>

	<!-- Actions -->
	<div class="flex items-center gap-1 flex-shrink-0">
		<button
			class="flex items-center gap-1.5 px-3 py-1.5 bg-primary text-white text-sm font-semibold rounded-full hover:bg-blue-600 transition-colors"
			on:click={() => openCompose()}
		>
			<PenSquare size={14} />
			Compose
		</button>
		<button
			class="ml-2 rounded-full"
			on:click={() => goto('/settings/accounts')}
			aria-label="Profile"
		>
			<Avatar name={$user?.name ?? ''} size="sm" />
		</button>
	</div>
</header>
