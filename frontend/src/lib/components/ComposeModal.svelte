<script lang="ts">
	import { X, Minus, Maximize2, Send, Clock, Trash2, Paperclip, Bold, Italic, Underline } from 'lucide-svelte';
	import { closeCompose, composeReply } from '$lib/stores/ui';
	import { accounts } from '$lib/stores/accounts';
	import { emailsAPI } from '$lib/api';
	import type { Address } from '$lib/types';
	import ProviderChip from './ProviderChip.svelte';
	import toast from 'svelte-french-toast';

	let toInput = '';
	let toAddresses: Address[] = [];
	let ccVisible = false;
	let ccInput = '';
	let subject = '';
	let bodyEl: HTMLDivElement;
	let sending = false;
	let selectedAccountId = '';
	$: if (!selectedAccountId && $accounts.length > 0) selectedAccountId = $accounts[0].id;

	$: if ($composeReply) {
		subject = $composeReply.subject.startsWith('Re:')
			? $composeReply.subject
			: `Re: ${$composeReply.subject}`;
		toAddresses = [{ name: $composeReply.fromName, address: $composeReply.fromAddress }];
	} else {
		subject = '';
		toAddresses = [];
	}

	function addToAddress() {
		const val = toInput.trim();
		if (val && val.includes('@')) {
			toAddresses = [...toAddresses, { name: val, address: val }];
			toInput = '';
		}
	}

	function removeAddress(i: number) {
		toAddresses = toAddresses.filter((_, idx) => idx !== i);
	}

	async function send() {
		if (!toAddresses.length || !subject || !selectedAccountId) return;
		sending = true;
		try {
			// NOTE: bodyEl.innerHTML reads the user's own composed content for outbound sending only.
			// This is not a sanitization concern — we are NOT rendering this HTML back into the DOM.
			// It is sent to the server as the outbound email body, so no XSS risk here.
			const bodyHtml = bodyEl?.innerHTML ?? '';
			const bodyText = bodyEl?.innerText ?? '';
			const ccAddresses = ccInput
				? ccInput.split(',').map((s) => s.trim()).filter(Boolean).map((a) => ({ name: a, address: a }))
				: undefined;
			await emailsAPI.send({
				accountId: selectedAccountId,
				to: toAddresses,
				cc: ccAddresses,
				subject,
				bodyHtml,
				bodyText,
				inReplyTo: $composeReply?.messageId
			});
			toast.success('Message sent');
			closeCompose();
		} catch (e: any) {
			toast.error(e.message ?? 'Failed to send');
		} finally {
			sending = false;
		}
	}

	function formatCommand(cmd: string) {
		document.execCommand(cmd, false);
		bodyEl?.focus();
	}
</script>

<!-- Backdrop -->
<div class="fixed inset-0 bg-black/20 backdrop-blur-sm z-40" on:click={closeCompose} role="presentation"></div>

<!-- Modal -->
<div
	class="fixed inset-0 flex items-center justify-center z-50 pointer-events-none px-4"
	role="dialog"
	aria-modal="true"
	aria-label="Compose email"
>
	<div class="w-full max-w-2xl bg-white rounded-xl shadow-modal-lg pointer-events-auto flex flex-col"
		style="max-height: 85vh;"
	>
		<!-- Header -->
		<div class="flex items-center justify-between px-4 py-3 border-b border-separator flex-shrink-0">
			<h2 class="text-base font-semibold text-text-primary">New Message</h2>
			<div class="flex items-center gap-1">
				<button class="p-1 rounded hover:bg-surface transition-colors" aria-label="Minimize"><Minus size={14} class="text-text-secondary" /></button>
				<button class="p-1 rounded hover:bg-surface transition-colors" aria-label="Expand"><Maximize2 size={14} class="text-text-secondary" /></button>
				<button class="p-1 rounded hover:bg-surface transition-colors" on:click={closeCompose} aria-label="Close"><X size={16} class="text-text-secondary" /></button>
			</div>
		</div>

		<!-- From -->
		<div class="flex items-center gap-3 px-4 py-2.5 border-b border-separator/60 flex-shrink-0">
			<span class="text-xs text-text-tertiary w-12 flex-shrink-0">From</span>
			<select
				class="flex-1 bg-transparent text-sm text-text-primary outline-none"
				bind:value={selectedAccountId}
			>
				{#each $accounts as account}
					<option value={account.id}>{account.email}</option>
				{/each}
			</select>
			{#if $accounts.find((a) => a.id === selectedAccountId)}
				<ProviderChip provider={$accounts.find((a) => a.id === selectedAccountId)?.provider ?? 'smtp'} small />
			{/if}
		</div>

		<!-- To -->
		<div class="flex items-start gap-3 px-4 py-2.5 border-b border-separator/60 flex-shrink-0">
			<span class="text-xs text-text-tertiary w-12 flex-shrink-0 pt-1">To</span>
			<div class="flex-1 flex flex-wrap gap-1.5 min-w-0">
				{#each toAddresses as addr, i}
					<span class="flex items-center gap-1 bg-primary-tint text-primary text-xs px-2 py-0.5 rounded-full">
						{addr.name || addr.address}
						<button on:click={() => removeAddress(i)} aria-label="Remove"><X size={11} /></button>
					</span>
				{/each}
				<input
					type="email"
					class="flex-1 min-w-24 text-sm outline-none text-text-primary placeholder-text-tertiary bg-transparent"
					placeholder="Add recipients..."
					bind:value={toInput}
					on:keydown={(e) => (e.key === 'Enter' || e.key === ',') && addToAddress()}
					on:blur={addToAddress}
				/>
			</div>
			<button class="text-xs text-primary hover:underline flex-shrink-0" on:click={() => (ccVisible = !ccVisible)}>
				Cc/Bcc
			</button>
		</div>

		<!-- Cc -->
		{#if ccVisible}
			<div class="flex items-center gap-3 px-4 py-2.5 border-b border-separator/60 flex-shrink-0">
				<span class="text-xs text-text-tertiary w-12 flex-shrink-0">Cc</span>
				<input
					type="text"
					class="flex-1 text-sm outline-none text-text-primary placeholder-text-tertiary bg-transparent"
					placeholder="Cc recipients..."
					bind:value={ccInput}
				/>
			</div>
		{/if}

		<!-- Subject -->
		<div class="flex items-center gap-3 px-4 py-2.5 border-b border-separator flex-shrink-0">
			<span class="text-xs text-text-tertiary w-12 flex-shrink-0">Subject</span>
			<input
				type="text"
				class="flex-1 text-sm text-text-primary outline-none bg-transparent"
				placeholder="Subject"
				bind:value={subject}
			/>
		</div>

		<!-- Formatting toolbar -->
		<div class="flex items-center gap-0.5 px-3 py-1.5 border-b border-separator/60 bg-surface/50 flex-shrink-0">
			<button class="p-1.5 rounded hover:bg-separator/60 transition-colors" on:click={() => formatCommand('bold')} title="Bold"><Bold size={13} class="text-text-secondary" /></button>
			<button class="p-1.5 rounded hover:bg-separator/60 transition-colors" on:click={() => formatCommand('italic')} title="Italic"><Italic size={13} class="text-text-secondary" /></button>
			<button class="p-1.5 rounded hover:bg-separator/60 transition-colors" on:click={() => formatCommand('underline')} title="Underline"><Underline size={13} class="text-text-secondary" /></button>
			<div class="w-px h-4 bg-separator mx-1"></div>
			<button class="p-1.5 rounded hover:bg-separator/60 transition-colors" title="Attach"><Paperclip size={13} class="text-text-secondary" /></button>
		</div>

		<!-- Body -->
		<div
			bind:this={bodyEl}
			contenteditable="true"
			class="flex-1 px-4 py-3 text-body text-text-primary outline-none overflow-y-auto min-h-[200px]"
			style="white-space: pre-wrap;"
			data-placeholder="Write your message…"
			role="textbox"
			aria-multiline="true"
			aria-label="Email body"
		></div>

		<!-- Footer -->
		<div class="flex items-center justify-between px-4 py-3 border-t border-separator flex-shrink-0">
			<div class="flex items-center gap-2">
				<button
					class="flex items-center gap-1.5 px-4 py-2 bg-primary text-white text-sm font-semibold rounded-full hover:bg-blue-600 transition-colors disabled:opacity-50"
					disabled={sending || !toAddresses.length}
					on:click={send}
				>
					<Send size={13} />
					{sending ? 'Sending…' : 'Send'}
				</button>
				<button class="flex items-center gap-1 text-sm text-text-secondary hover:text-text-primary transition-colors px-2 py-1.5">
					<Clock size={13} />
					Schedule
				</button>
			</div>
			<div class="flex items-center gap-2">
				<button class="text-sm text-text-secondary hover:text-text-primary transition-colors">Save Draft</button>
				<button class="p-1.5 rounded hover:bg-surface transition-colors" on:click={closeCompose} aria-label="Discard">
					<Trash2 size={15} class="text-text-secondary hover:text-danger" />
				</button>
			</div>
		</div>
	</div>
</div>

<style>
	[contenteditable]:empty:before {
		content: attr(data-placeholder);
		color: #AEAEB2;
		pointer-events: none;
	}
</style>
