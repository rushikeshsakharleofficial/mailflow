<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/stores';
	import { emailsAPI } from '$lib/api';
	import {
		emails, selectedEmail, emailsLoading, emailsTotal, currentPage,
		updateEmailInList, removeEmailFromList
	} from '$lib/stores/emails';
	import EmailList from '$lib/components/EmailList.svelte';
	import EmailView from '$lib/components/EmailView.svelte';
	import { wsMessages } from '$lib/ws';
	import { openCompose } from '$lib/stores/ui';
	import type { Email } from '$lib/types';
	import toast from 'svelte-french-toast';
	import { isAuthenticated } from '$lib/stores/auth';

	$: folder = $page.params.folder;

	async function loadEmails(f: string) {
		emailsLoading.set(true);
		try {
			const res = await emailsAPI.list(f, { page: 1 });
			emails.set(res.emails);
			emailsTotal.set(res.total);
		} catch (e: any) {
			toast.error('Failed to load emails');
		} finally {
			emailsLoading.set(false);
		}
	}

	$: if ($isAuthenticated) loadEmails(folder);

	// Select from URL query
	$: {
		const id = $page.url.searchParams.get('id');
		if (id) {
			const found = $emails.find((e) => e.id === id);
			if (found) selectedEmail.set(found);
		}
	}

	async function selectEmail(email: Email) {
		selectedEmail.set(email);
		if (!email.isRead) {
			updateEmailInList(email.id, { isRead: true });
			await emailsAPI.markRead(email.id, true).catch(() => {});
		}
	}

	async function starEmail(id: string, starred: boolean) {
		updateEmailInList(id, { isStarred: starred });
		await emailsAPI.star(id, starred).catch(() => {});
	}

	async function deleteEmail(id: string) {
		removeEmailFromList(id);
		try {
			await emailsAPI.delete(id);
			toast.success('Moved to Trash');
		} catch {
			toast.error('Delete failed');
		}
	}

	// WebSocket new-email events
	const unsubWS = wsMessages.subscribe((msg) => {
		if (!msg) return;
		if (msg.type === 'new_email') {
			loadEmails(folder);
		}
	});
	onDestroy(unsubWS);

	// Keyboard shortcuts
	function onKey(e: KeyboardEvent) {
		if (document.activeElement?.tagName === 'INPUT' ||
		    document.activeElement?.tagName === 'TEXTAREA' ||
		    (document.activeElement as HTMLElement)?.contentEditable === 'true') return;
		if (e.key === 'n' || e.key === 'N') openCompose();
		if (e.key === 'r' && $selectedEmail) openCompose($selectedEmail);
		if (e.key === '#' && $selectedEmail) deleteEmail($selectedEmail.id);
	}

	onMount(() => {
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	});

	$: unreadCount = $emails.filter((e) => !e.isRead).length;
</script>

<div class="flex h-full overflow-hidden">
	<!-- Email list panel -->
	<div class="flex-shrink-0 border-r border-separator overflow-hidden" style="width: var(--list-width)">
		<EmailList
			emails={$emails}
			loading={$emailsLoading}
			selectedId={$selectedEmail?.id ?? null}
			{folder}
			{unreadCount}
			on:select={(e) => selectEmail(e.detail)}
			on:star={(e) => starEmail(e.detail.id, e.detail.starred)}
		/>
	</div>

	<!-- Reading pane -->
	<div class="flex-1 overflow-hidden">
		<EmailView
			email={$selectedEmail}
			on:reply={(e) => openCompose(e.detail)}
			on:replyAll={(e) => openCompose(e.detail)}
			on:delete={(e) => deleteEmail(e.detail)}
			on:star={(e) => starEmail(e.detail.id, e.detail.starred)}
		/>
	</div>
</div>
