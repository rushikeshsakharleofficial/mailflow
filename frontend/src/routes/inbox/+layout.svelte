<script lang="ts">
	import Toolbar from '$lib/components/Toolbar.svelte';
	import Sidebar from '$lib/components/Sidebar.svelte';
	import { sidebarOpen } from '$lib/stores/ui';
</script>

<div class="flex flex-col h-screen overflow-hidden">
	<Toolbar />
	<div class="flex flex-1 overflow-hidden">
		<!-- Sidebar -->
		{#if $sidebarOpen}
			<div class="flex-shrink-0 overflow-hidden transition-all" style="width: var(--sidebar-width)">
				<Sidebar />
			</div>
		{/if}

		<!-- Content area -->
		<div class="flex-1 overflow-hidden">
			<slot />
		</div>
	</div>
</div>
