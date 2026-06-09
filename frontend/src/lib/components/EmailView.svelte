<script lang="ts">
	import type { Email } from '$lib/types';
	import Avatar from './Avatar.svelte';
	import { Reply, ReplyAll, Forward, Archive, Trash2, MoreHorizontal, Star, Paperclip } from 'lucide-svelte';
	import { createEventDispatcher } from 'svelte';
	import { formatFileSize } from '$lib/utils';
	import DOMPurify from 'dompurify';

	export let email: Email | null = null;

	const dispatch = createEventDispatcher<{
		reply: Email;
		replyAll: Email;
		forward: Email;
		delete: string;
		star: { id: string; starred: boolean };
	}>();

	function fmt(dateStr?: string) {
		if (!dateStr) return '';
		return new Date(dateStr).toLocaleString([], {
			year: 'numeric', month: 'short', day: 'numeric',
			hour: '2-digit', minute: '2-digit'
		});
	}
</script>

{#if !email}
	<div class="flex flex-col items-center justify-center h-full text-text-tertiary select-none">
		<span class="text-5xl mb-3">✉️</span>
		<p class="text-base font-medium text-text-secondary">Select a message to read</p>
		<p class="text-sm mt-1">Choose from your inbox on the left</p>
	</div>
{:else}
	<div class="flex flex-col h-full overflow-hidden">
		<!-- Subject + Actions toolbar -->
		<div class="flex items-start justify-between gap-4 px-6 pt-5 pb-3 flex-shrink-0 border-b border-separator">
			<h1 class="text-xl font-semibold text-text-primary leading-tight flex-1 min-w-0">
				{email.subject || '(no subject)'}
			</h1>
			<div class="flex items-center gap-1 flex-shrink-0">
				<button class="p-1.5 rounded hover:bg-surface transition-colors" on:click={() => dispatch('reply', email)} title="Reply">
					<Reply size={16} class="text-text-secondary" />
				</button>
				<button class="p-1.5 rounded hover:bg-surface transition-colors" on:click={() => dispatch('replyAll', email)} title="Reply All">
					<ReplyAll size={16} class="text-text-secondary" />
				</button>
				<button class="p-1.5 rounded hover:bg-surface transition-colors" on:click={() => dispatch('forward', email)} title="Forward">
					<Forward size={16} class="text-text-secondary" />
				</button>
				<div class="w-px h-4 bg-separator mx-1"></div>
				<button
					class="p-1.5 rounded hover:bg-surface transition-colors"
					on:click={() => dispatch('star', { id: email.id, starred: !email.isStarred })}
					title={email.isStarred ? 'Unstar' : 'Star'}
				>
					<Star size={16} class={email.isStarred ? 'fill-warning text-warning' : 'text-text-secondary'} />
				</button>
				<button class="p-1.5 rounded hover:bg-surface transition-colors" on:click={() => dispatch('delete', email.id)} title="Delete">
					<Trash2 size={16} class="text-text-secondary hover:text-danger" />
				</button>
				<button class="p-1.5 rounded hover:bg-surface transition-colors" title="More">
					<MoreHorizontal size={16} class="text-text-secondary" />
				</button>
			</div>
		</div>

		<!-- From / metadata -->
		<div class="flex items-start gap-3 px-6 py-3 flex-shrink-0">
			<Avatar name={email.fromName || email.fromAddress} size="lg" />
			<div class="flex-1 min-w-0">
				<div class="flex items-baseline gap-2">
					<span class="font-semibold text-text-primary text-base">{email.fromName || email.fromAddress}</span>
					<span class="text-sm text-text-tertiary">&lt;{email.fromAddress}&gt;</span>
				</div>
				<div class="text-sm text-text-secondary mt-0.5">
					To: {email.toAddresses?.map((a) => a.name || a.address).join(', ')}
				</div>
				{#if email.ccAddresses?.length}
					<div class="text-sm text-text-secondary">
						Cc: {email.ccAddresses.map((a) => a.name || a.address).join(', ')}
					</div>
				{/if}
			</div>
			<span class="text-xs text-text-tertiary flex-shrink-0 mt-0.5">{fmt(email.sentAt)}</span>
		</div>

		<!-- Labels -->
		{#if email.labels?.length}
			<div class="flex gap-1.5 px-6 pb-2 flex-shrink-0">
				{#each email.labels as label}
					<span class="text-xs bg-primary-tint text-primary px-2 py-0.5 rounded-full">{label}</span>
				{/each}
			</div>
		{/if}

		<div class="h-px bg-separator flex-shrink-0 mx-6"></div>

		<!-- Body -->
		<div class="flex-1 overflow-y-auto px-6 py-4">
			{#if email.bodyHtml}
				<div class="prose prose-sm max-w-none text-text-primary">
					{@html DOMPurify.sanitize(email.bodyHtml ?? '', { FORCE_BODY: true, USE_PROFILES: { html: true } })}
				</div>
			{:else}
				<pre class="whitespace-pre-wrap font-sans text-body text-text-primary leading-relaxed">{email.bodyText}</pre>
			{/if}

			<!-- Attachments -->
			{#if email.attachments?.length}
				<div class="mt-6 pt-4 border-t border-separator">
					<p class="text-sm font-medium text-text-secondary mb-2">
						<Paperclip size={13} class="inline mr-1" />{email.attachments.length} Attachment{email.attachments.length > 1 ? 's' : ''}
					</p>
					<div class="flex flex-wrap gap-2">
						{#each email.attachments as att}
							<a
								href={att.url || '#'}
								class="flex items-center gap-2 px-3 py-2 bg-surface rounded-lg text-sm hover:bg-separator/50 transition-colors"
								download={att.filename}
							>
								<Paperclip size={13} class="text-text-tertiary" />
								<span class="text-text-primary">{att.filename}</span>
								<span class="text-xs text-text-tertiary">{formatFileSize(att.size)}</span>
							</a>
						{/each}
					</div>
				</div>
			{/if}
		</div>

		<!-- Quick reply bar -->
		<div class="flex-shrink-0 border-t border-separator px-6 py-3">
			<button
				class="w-full text-left px-4 py-2.5 rounded-lg bg-surface text-sm text-text-tertiary hover:bg-separator/40 transition-colors"
				on:click={() => dispatch('reply', email)}
			>
				Reply to {email.fromName || email.fromAddress}…
			</button>
		</div>
	</div>
{/if}
