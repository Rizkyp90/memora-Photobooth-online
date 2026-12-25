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
	const close = (code: string) => run(() => adminApi.post(`/rooms/${code}/close`, {}), `Room ${code} closed.`);
	const live = $derived(data.rooms?.live ?? []);
	const recent = $derived(data.rooms?.recent ?? []);
</script>

<svelte:head><title>Rooms | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Rooms</h1>
<p class="mt-1 max-w-2xl text-plum-soft">
	Live rooms are held in the backend process. Names and presence last only while the room is open. Closing a room
	tells everyone in it at once, and the photos already uploaded stay available to the host.
</p>

<div class="mt-4 max-w-2xl"><StatusMessage {error} {success} /></div>

{#if data.rooms === null}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">Rooms could not be loaded. Reload the page.</p>
{:else}
	<h2 class="mt-8 text-xl font-extrabold">Live now ({live.length})</h2>
	{#if live.length === 0}
		<p class="mt-2 text-plum-soft">No room is open right now.</p>
	{:else}
		<ul class="mt-3 grid gap-4 lg:grid-cols-2">
			{#each live as r (r.code)}
				<li class="rounded-lg border border-line bg-white p-4">
					<div class="flex flex-wrap items-start justify-between gap-2">
						<div>
							<p class="font-display text-xl font-black tracking-widest">{r.code}</p>
							<p class="text-sm text-plum-soft">{r.status}, {r.participants.length} of {r.capacity} joined, {r.photosPerPerson} {r.photosPerPerson === 1 ? 'photo' : 'photos'} each</p>
						</div>
						<ConfirmDelete label="Close room" confirmLabel="Yes, close it" disabled={busy} onconfirm={() => close(r.code)} />
					</div>
					<ul class="mt-3 flex flex-wrap gap-2">
						{#each r.participants as p (p.id)}
							<li class="rounded-md border border-line px-2.5 py-1 text-sm">
								<span class="font-bold">{p.name}</span>
								{#if p.host}<span class="text-xs font-bold text-rose"> host</span>{/if}
								<span class="text-plum-soft"> · {p.online ? 'online' : 'offline'} · {p.status}</span>
							</li>
						{/each}
					</ul>
					<p class="mt-3 text-sm text-plum-soft">Opened {formatDateTime(r.createdAt)}. Ends {formatDateTime(r.expiresAt)} if nothing happens.</p>
				</li>
			{/each}
		</ul>
	{/if}

	<h2 class="mt-10 text-xl font-extrabold">Recent rooms</h2>
	{#if recent.length === 0}
		<p class="mt-2 text-plum-soft">No rooms have been created yet.</p>
	{:else}
		<div class="mt-3 overflow-x-auto rounded-lg border border-line bg-white">
			<table class="w-full text-left text-sm">
				<thead class="border-b border-line text-plum-soft">
					<tr>
						<th class="px-4 py-2 font-bold">Code</th>
						<th class="px-4 py-2 font-bold">Status</th>
						<th class="px-4 py-2 font-bold">Size</th>
						<th class="px-4 py-2 font-bold">Submitted</th>
						<th class="px-4 py-2 font-bold">Opened</th>
						<th class="px-4 py-2 font-bold">Expires</th>
						<th class="px-4 py-2"><span class="sr-only">Actions</span></th>
					</tr>
				</thead>
				<tbody>
					{#each recent as r (r.code + r.createdAt)}
						<tr class="border-b border-line last:border-0">
							<td class="px-4 py-2 font-bold tracking-widest">{r.code}</td>
							<td class="px-4 py-2">{r.status}{r.live ? ' (live)' : ''}</td>
							<td class="px-4 py-2">{r.capacity} people, {r.photosPerPerson} each</td>
							<td class="px-4 py-2">{r.submissions}</td>
							<td class="px-4 py-2">{formatDateTime(r.createdAt)}</td>
							<td class="px-4 py-2">{formatDateTime(r.expiresAt)}</td>
							<td class="px-4 py-2 text-right">
								{#if r.status === 'waiting' || r.status === 'capturing' || r.status === 'composing'}
									<ConfirmDelete label="Close" confirmLabel="Yes, close" disabled={busy} onconfirm={() => close(r.code)} />
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
{/if}
