<script lang="ts">
	export let name = '';
	export let size: 'sm' | 'md' | 'lg' = 'md';

	const sizeMap = { sm: 'w-7 h-7 text-2xs', md: 'w-9 h-9 text-xs', lg: 'w-10 h-10 text-sm' };

	const colors = [
		'#007AFF','#5856D6','#FF2D55','#FF9500','#34C759','#00C7BE','#32ADE6','#AF52DE'
	];

	function getColor(str: string) {
		let hash = 0;
		for (let i = 0; i < str.length; i++) hash = str.charCodeAt(i) + ((hash << 5) - hash);
		return colors[Math.abs(hash) % colors.length];
	}

	function initials(str: string) {
		const parts = str.trim().split(/\s+/);
		return parts.length >= 2
			? (parts[0][0] + parts[parts.length - 1][0]).toUpperCase()
			: str.slice(0, 2).toUpperCase();
	}

	$: bg = getColor(name || '?');
	$: init = initials(name || '?');
	$: cls = sizeMap[size];
</script>

<span
	class="rounded-full flex items-center justify-center font-semibold text-white flex-shrink-0 {cls}"
	style="background: {bg};"
	aria-label={name}
>
	{init}
</span>
