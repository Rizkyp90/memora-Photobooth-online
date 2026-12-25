<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { adminApi } from '$lib/admin/client';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import { formatDateTime } from '$lib/gallery';

	let { data } = $props();
	let error = $state('');
	let success = $state('');
	let busy = $state(false);

	async function run(action: () => Promise<{ ok: boolean; message?: string }>, done: string) {
		busy = true; error = ''; success = '';
		const r = await action();
		busy = false;
		if (!r.ok) { error = r.message ?? ''; return; }
		success = done;
		await invalidateAll();
	}
</script>

<svelte:head><title>Guestbooks | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Guestbooks</h1>
<p class="mt-1 text-plum-soft">The latest 200 messages. Closing a guestbook hides all of it, and its owner cannot reopen it.</p>
<nav aria-label="Message filter" class="mt-4 flex flex-wrap gap-2">
	{#each [['all', 'All'], ['reported', 'Reported'], ['hidden', 'Hidden']] as [k, label]}
		<a href="/admin/guestbooks?filter={k}" aria-current={data.filter === k ? 'page' : undefined}
			class="rounded-md border border-line bg-white px-3.5 py-1.5 text-sm font-bold hover:bg-blush aria-[current=page]:border-plum aria-[current=page]:bg-pink/50">{label}</a>
	{/each}
</nav>
<div class="mt-4 max-w-2xl"><StatusMessage {error} {success} /></div>

{#if data.entries === null}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">Messages could not be loaded. Reload the page.</p>
{:else if data.entries.length === 0}
	<p class="mt-6 text-plum-soft">{data.filter === 'all' ? 'No messages yet.' : 'No messages match this filter.'}</p>
{:else}
	<ul class="mt-4 max-w-3xl divide-y divide-line rounded-lg border border-line bg-white">
		{#each data.entries as m (m.id)}
			<li class="p-4">
				<p class="text-sm text-plum-soft"><strong class="text-plum">{m.author}</strong>, {formatDateTime(m.createdAt)}. Guestbook {m.shareId.slice(0, 6)}{m.live ? '' : ', link off'}{m.blocked ? ', closed' : ''}</p>
				<p class="mt-1 whitespace-pre-line break-words">{m.message}</p>
				{#if m.reports > 0 || m.hidden}<p class="mt-1 text-sm font-bold text-danger">{m.reports > 0 ? `Reported ${m.reports} ${m.reports === 1 ? 'time' : 'times'}. ` : ''}{m.hidden ? 'Hidden.' : ''}</p>{/if}
				<div class="mt-2 flex flex-wrap gap-2">
					<button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => run(() => adminApi.patch(`/guestbook/messages/${m.id}`, { hidden: !m.hidden }), m.hidden ? 'Message restored.' : 'Message hidden.')}>{m.hidden ? 'Restore' : 'Hide'}</button>
					{#if m.reports > 0 && !m.hidden}<button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => run(() => adminApi.patch(`/guestbook/messages/${m.id}`, { hidden: false }), 'Reports cleared.')}>Clear reports</button>{/if}
					<button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => run(() => adminApi.post(`/guestbook/links/${m.shareId}/block`, { blocked: !m.blocked }), m.blocked ? 'Guestbook reopened.' : 'Guestbook closed.')}>{m.blocked ? 'Reopen guestbook' : 'Close guestbook'}</button>
					<ConfirmDelete disabled={busy} onconfirm={() => run(() => adminApi.del(`/guestbook/messages/${m.id}`), 'Message deleted.')} />
				</div>
			</li>
		{/each}
	</ul>
{/if}
