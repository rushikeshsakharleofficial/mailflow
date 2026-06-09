<script lang="ts">
	export let provider: 'google' | 'outlook' | 'zoho' | 'smtp';
	export let small = false;

	const map: Record<string, { label: string; bg: string; text: string }> = {
		google: { label: 'Gmail', bg: '#FEE2E2', text: '#DC2626' },
		outlook: { label: 'Outlook', bg: '#DBEAFE', text: '#1D4ED8' },
		zoho: { label: 'Zoho', bg: '#FEF3C7', text: '#D97706' },
		smtp: { label: 'SMTP', bg: '#F3F4F6', text: '#6B7280' }
	};

	$: info = map[provider] ?? map.smtp;
</script>

<span
	class="inline-flex items-center font-medium rounded-full py-0.5 {small ? 'text-2xs px-1.5' : 'text-xs px-2'}"
	style="background: {info.bg}; color: {info.text};"
>
	{info.label}
</span>
