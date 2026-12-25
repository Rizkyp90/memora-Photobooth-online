<script lang="ts">
	import ConfirmDelete from '$lib/components/ConfirmDelete.svelte';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import ParticipantList from './ParticipantList.svelte';
	import { roomApi, type Person, type RoomSnapshot } from '$lib/rooms/api';

	let { snap, onleft }: { snap: RoomSnapshot; onleft: () => void } = $props();
	let error = $state('');
	let copied = $state('');
	let busy = $state(false);

	const me = $derived(snap.participants.find((p) => p.isMe)!);
	const invite = $derived(`${location.origin}/room/join?code=${snap.code}`);
	const reason = $derived.by(() => {
		if (snap.participants.length < 2) return 'Waiting for a friend to join.';
		const offline = snap.participants.find((p) => !p.online);
		if (offline) return `${offline.name} is offline.`;
		const waiting = snap.participants.find((p) => !p.host && p.status !== 'ready');
		return waiting ? `${waiting.name} is not ready yet.` : '';
	});

	async function run<T>(f: () => Promise<{ ok: boolean; message?: string }>) {
		busy = true; error = '';
		const r = await f();
		busy = false;
		if (!r.ok) error = r.message ?? '';
		return r.ok;
	}
	async function copy(text: string, what: string) {
		try { await navigator.clipboard.writeText(text); copied = what; setTimeout(() => (copied = ''), 2000); } catch { error = 'Copying is not available here. Select the text and copy it.'; }
	}
	const canShare = typeof navigator !== 'undefined' && 'share' in navigator;
	const share = () => navigator.share({ title: 'Join my Memora room', text: `Join my photobooth room with code ${snap.code}`, url: invite }).catch(() => {});
	const remove = (p: Person) => run(() => roomApi.kick(snap.code, p.id));
	const leave = async () => { if (await run(() => roomApi.leave(snap.code))) onleft(); };
	const closeRoom = async () => { if (await run(() => roomApi.close(snap.code))) onleft(); };
	const expires = $derived(new Intl.DateTimeFormat(undefined, { timeStyle: 'short' }).format(new Date(snap.expiresAt)));
</script>

<div class="grid gap-8 lg:grid-cols-[1fr_320px]">
	<div class="space-y-6">
		<section class="rounded-lg border border-line bg-white p-5 shadow-paper">
			<p class="label">Room code</p>
			<p class="font-display text-[clamp(1.6rem,8.5vw,3rem)] font-black tracking-[0.14em]" aria-label="Room code {snap.code.split('').join(' ')}">{snap.code}</p>
			<div class="mt-3 flex flex-wrap gap-2">
				<button class="btn btn-ghost btn-sm" onclick={() => copy(snap.code, 'code')}>{copied === 'code' ? 'Copied' : 'Copy code'}</button>
				<button class="btn btn-ghost btn-sm" onclick={() => copy(invite, 'link')}>{copied === 'link' ? 'Copied' : 'Copy invite link'}</button>
				{#if canShare}<button class="btn btn-plum btn-sm" onclick={share}>Invite</button>{/if}
			</div>
			<p class="mt-3 break-all text-sm text-plum-soft">{invite}</p>
		</section>

		<section aria-labelledby="who">
			<h2 id="who" class="mb-3 text-xl font-extrabold">In the room ({snap.participants.length} of {snap.capacity})</h2>
			<ParticipantList people={snap.participants} capacity={snap.capacity} per={snap.photosPerPerson} canRemove={snap.isHost} onremove={remove} />
		</section>
	</div>

	<aside class="h-fit space-y-5 rounded-lg border border-line bg-white p-5 shadow-paper">
		<div>
			<h2 class="text-xl font-extrabold">Session</h2>
			<p class="mt-1 text-sm text-plum-soft">{snap.photosPerPerson} photo{snap.photosPerPerson === 1 ? '' : 's'} each, {snap.countdownSeconds} second countdown.</p>
		</div>

		{#if snap.isHost}
			<fieldset class="space-y-3" disabled={busy}>
				<legend class="label">Photos each</legend>
				<div class="flex gap-2">
					{#each [1, 2, 3, 4] as n}<button class="btn btn-ghost btn-sm" aria-pressed={snap.photosPerPerson === n} onclick={() => run(() => roomApi.config(snap.code, n, snap.countdownSeconds))}>{n}</button>{/each}
				</div>
				<p class="label">Countdown</p>
				<div class="flex gap-2">
					{#each [3, 5, 10] as n}<button class="btn btn-ghost btn-sm" aria-pressed={snap.countdownSeconds === n} onclick={() => run(() => roomApi.config(snap.code, snap.photosPerPerson, n))}>{n} s</button>{/each}
				</div>
				<label class="flex items-center gap-2 text-sm font-bold"><input type="checkbox" checked={snap.locked} onchange={(e) => run(() => roomApi.lock(snap.code, e.currentTarget.checked))} /> Lock the room (no new people)</label>
			</fieldset>
			<div>
				<button class="btn btn-plum w-full py-3 text-base" disabled={busy || !!reason} onclick={() => run(() => roomApi.start(snap.code))}>Start session</button>
				{#if reason}<p class="mt-2 text-sm text-plum-soft">{reason}</p>{/if}
			</div>
			<ConfirmDelete label="Close room" confirmLabel="Yes, close it" disabled={busy} onconfirm={closeRoom} />
		{:else}
			<button class="btn w-full py-3 text-base {me.status === 'ready' ? 'btn-ghost' : 'btn-plum'}" disabled={busy} aria-pressed={me.status === 'ready'} onclick={() => run(() => roomApi.ready(snap.code, me.status !== 'ready'))}>
				{me.status === 'ready' ? 'Ready. Tap to undo' : 'I am ready'}
			</button>
			<p class="text-sm text-plum-soft">The host starts the session once everyone is ready.</p>
			<ConfirmDelete label="Leave room" confirmLabel="Yes, leave" disabled={busy} onconfirm={leave} />
		{/if}
		<StatusMessage {error} />
		<p class="text-xs text-plum-soft">The room closes if nothing happens for a while. Right now that would be around {expires}.</p>
	</aside>
</div>
