<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { adminApi } from '$lib/admin/client';
	import { formatBytes } from '$lib/format';
	import { formatDateTime, sessionName, styleName } from '$lib/gallery';
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';

	let { data } = $props();
	let error = $state('');
	let success = $state('');
	let busy = $state(false);

	const sessions = $derived(data.gallery?.sessions ?? []);
	const storage = $derived(data.gallery?.storage);

	async function run(action: () => Promise<{ ok: boolean; message?: string }>, done: string) {
		busy = true; error = ''; success = '';
		const r = await action();
		busy = false;
		if (!r.ok) { error = r.message ?? ''; return; }
		success = done;
		await invalidateAll();
	}
	const remove = (id: string) => run(() => adminApi.del(`/gallery/${id}`), 'Session and its files deleted.');
</script>

<svelte:head><title>Gallery | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Gallery</h1>
<p class="mt-1 max-w-2xl text-plum-soft">
	Stored photo sessions. Deleting a session removes its photos, its finished images and its share links. Catalog assets are not touched.
</p>

{#if storage}
	<dl class="mt-5 grid gap-px overflow-hidden rounded-lg border border-line bg-line sm:grid-cols-3">
		{#each [
			['User photos', `${storage.photoFiles.toLocaleString()} files`, formatBytes(storage.photoBytes)],
			['Finished images', `${storage.compositionFiles.toLocaleString()} files`, formatBytes(storage.compositionBytes)],
			['Catalog assets', `${storage.assetFiles.toLocaleString()} files`, formatBytes(storage.assetBytes)]
		] as [label, count, size]}
			<div class="bg-white p-4">
				<dt class="text-sm text-plum-soft">{label}</dt>
				<dd class="mt-1 font-display text-2xl font-black">{size}</dd>
				<dd class="text-sm text-plum-soft">{count}</dd>
			</div>
		{/each}
	</dl>
{/if}

<nav aria-label="Session filter" class="mt-5 flex flex-wrap gap-2">
	{#each [['all', 'All'], ['solo', 'Solo'], ['group', 'Group'], ['finished', 'Finished'], ['expired', 'Expired']] as [k, label]}
		<a href="/admin/gallery?filter={k}" aria-current={data.filter === k ? 'page' : undefined}
			class="rounded-md border border-line bg-white px-3.5 py-1.5 text-sm font-bold hover:bg-blush aria-[current=page]:border-plum aria-[current=page]:bg-pink/50">{label}</a>
	{/each}
</nav>
<div class="mt-4 max-w-2xl"><StatusMessage {error} {success} /></div>

{#if data.gallery === null}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">Sessions could not be loaded. Reload the page.</p>
{:else if sessions.length === 0}
	<p class="mt-6 text-plum-soft">{data.filter === 'all' ? 'No photo sessions are stored yet.' : 'No sessions match this filter.'}</p>
{:else}
	<div class="mt-4 overflow-x-auto rounded-lg border border-line bg-white">
		<table class="w-full text-left text-sm">
			<thead class="border-b border-line text-plum-soft">
				<tr>
					<th class="px-4 py-2 font-bold">Session</th>
					<th class="px-4 py-2 font-bold">Type</th>
					<th class="px-4 py-2 font-bold">Photos</th>
					<th class="px-4 py-2 font-bold">Storage</th>
					<th class="px-4 py-2 font-bold">Shares</th>
					<th class="px-4 py-2 font-bold">Created</th>
					<th class="px-4 py-2 font-bold">Expires</th>
					<th class="px-4 py-2"><span class="sr-only">Actions</span></th>
				</tr>
			</thead>
			<tbody>
				{#each sessions as s (s.id)}
					<tr class="border-b border-line last:border-0">
						<td class="px-4 py-2">
							<p class="font-bold">{sessionName(s.title, s.kind)}</p>
							<p class="text-xs text-plum-soft">{s.id.slice(0, 8)}{s.roomCode ? `, room ${s.roomCode}` : ''}</p>
						</td>
						<td class="px-4 py-2">{styleName(s.mode)}{s.hasExport ? ', saved' : ''}</td>
						<td class="px-4 py-2">{s.photoCount}</td>
						<td class="px-4 py-2">{formatBytes(s.photoBytes)}</td>
						<td class="px-4 py-2">{s.liveShares}</td>
						<td class="px-4 py-2">{formatDateTime(s.createdAt)}</td>
						<td class="px-4 py-2">
							{formatDateTime(s.expiresAt)}
							{#if s.expired}<span class="ml-1 font-bold text-danger">expired</span>{/if}
						</td>
						<td class="px-4 py-2 text-right">
							<ConfirmDelete disabled={busy} onconfirm={() => remove(s.id)} />
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
	<p class="mt-3 text-sm text-plum-soft">The newest 100 sessions are listed. Expired sessions are removed automatically by the retention job.</p>
{/if}
