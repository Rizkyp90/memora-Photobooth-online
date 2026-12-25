<script lang="ts">
	import QRCode from 'qrcode';
	import { onMount } from 'svelte';
	import { forgetShare, recallShare, rememberShare, studioApi, type ShareRecord } from '$lib/studio/api';
	import type { GuestbookSettings } from '$lib/types';
	import StatusMessage from './StatusMessage.svelte';

	type Props = {
		sessionId: string;
		/** Renders and stores the current design. Only the editor can do that; without it the stored picture is shared. */
		prepare?: () => Promise<string | null>;
		share?: ShareRecord | null;
		/** True once we know whether a link exists. */
		checked?: boolean;
		onchange?: () => void;
	};
	let { sessionId, prepare, share = $bindable(null), checked = $bindable(false), onchange }: Props = $props();

	let token = $state<string | null>(null);
	let caption = $state('');
	let visibility = $state<'public' | 'private'>('public');
	let qr = $state('');
	let busy = $state(false);
	let copied = $state(false);
	let error = $state('');
	let notice = $state('');

	const url = $derived(token ? `${location.origin}/share/${token}` : '');
	const bookUrl = $derived(token ? `/guestbook/${token}` : '');
	const fmt = (d: string) => new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(d));

	onMount(async () => {
		const preferred = fetch('/api/public/settings')
			.then((res) => (res.ok ? res.json() : null))
			.then((body) => (body?.data?.defaultShareVisibility === 'private' ? 'private' : 'public') as 'public' | 'private')
			.catch(() => 'public' as const);
		const r = await studioApi.listShares(sessionId);
		if (!r.ok) { error = r.message; return; }
		const live = r.data.find((s) => s.active);
		if (live) {
			share = live;
			caption = live.caption;
			visibility = live.visibility;
			const known = recallShare(sessionId);
			token = known && known.shareId === live.id ? known.token : null;
		} else {
			visibility = await preferred;
		}
		checked = true;
	});

	$effect(() => {
		if (!url) { qr = ''; return; }
		void QRCode.toDataURL(url, { width: 480, margin: 2, errorCorrectionLevel: 'M', color: { dark: '#392936', light: '#ffffff' } }).then((d) => (qr = d));
	});

	async function publish(newLink: boolean) {
		busy = true; error = ''; notice = '';
		const problem = prepare ? await prepare() : null;
		if (problem) error = problem;
		else if (newLink || !share?.active) {
			const r = await studioApi.createShare(sessionId, { caption, visibility });
			if (!r.ok) error = r.message;
			else {
				share = r.data.share; token = r.data.token;
				rememberShare(sessionId, share.id, token);
				notice = 'Your link and QR code are ready.';
				onchange?.();
			}
		} else notice = 'The shared image was updated. The link stays the same.';
		busy = false;
	}

	async function update(body: { caption?: string; visibility?: string; guestbook?: Partial<GuestbookSettings> }, done: string) {
		if (!share) return;
		busy = true; error = ''; notice = '';
		const r = await studioApi.updateShare(sessionId, share.id, body);
		busy = false;
		if (!r.ok) { error = r.message; return; }
		share = r.data;
		notice = done;
	}
	const setBook = (key: keyof GuestbookSettings, value: boolean) => update({ guestbook: { [key]: value } }, 'Guestbook settings saved.');

	async function turnOff() {
		if (!share) return;
		error = ''; notice = '';
		const r = await studioApi.revokeShare(sessionId, share.id);
		if (!r.ok) { error = r.message; return; }
		forgetShare(sessionId);
		share = null; token = null;
		notice = 'The link is turned off. Anyone who has it will see that it is no longer available.';
		onchange?.();
	}

	async function copy() {
		try { await navigator.clipboard.writeText(url); copied = true; setTimeout(() => (copied = false), 2000); } catch { error = 'Copying is not available here. Select the link and copy it.'; }
	}
</script>

<section aria-labelledby="share-title" class="space-y-3 border-t border-line pt-5">
	<h3 id="share-title" class="text-lg font-extrabold">Share with a QR code</h3>
	{#if !checked}
		{#if !error}<p class="text-sm text-plum-soft" role="status">Checking your link</p>{/if}
	{:else}
		<div class="grid gap-3 sm:grid-cols-2">
			<div class="sm:col-span-2"><label class="label" for="sh-cap">Caption (optional)</label><input id="sh-cap" class="field" maxlength="200" bind:value={caption} placeholder="Say something about this moment" /></div>
			<div><label class="label" for="sh-vis">Who can open it</label><select id="sh-vis" class="field" bind:value={visibility}><option value="public">Anyone with the link</option><option value="private">Only this browser</option></select></div>
		</div>

		{#if share?.active}
			{#if token}
				<div class="grid items-center gap-4 sm:grid-cols-[160px_1fr]">
					{#if qr}<img src={qr} alt="QR code for your shared result" class="w-40 rounded-md border border-line bg-white" />{/if}
					<div class="min-w-0 space-y-2">
						<label class="label" for="sh-url">Link</label>
						<input id="sh-url" class="field !p-2 text-sm" readonly value={url} onfocus={(e) => e.currentTarget.select()} />
						<div class="flex flex-wrap gap-2">
							<button class="btn btn-ghost btn-sm" onclick={copy}>{copied ? 'Copied' : 'Copy link'}</button>
							{#if qr}<a class="btn btn-ghost btn-sm" href={qr} download="memora-qr.png">Download QR</a>{/if}
							<a class="btn btn-ghost btn-sm" href={url} target="_blank" rel="noopener">Open</a>
						</div>
					</div>
				</div>
			{:else}
				<p class="rounded-md bg-butter/50 p-3 text-sm">A link exists, but this browser does not have its address any more, so the QR code cannot be shown. Create a new link to get a fresh one.</p>
			{/if}
			<p class="text-sm text-plum-soft">Available until {fmt(share.expiresAt)}. Your photos for this session are kept until then.</p>
			<div class="flex flex-wrap gap-2">
				{#if prepare}<button class="btn btn-plum btn-sm" disabled={busy} onclick={() => publish(false)}>{busy ? 'Working' : 'Update shared image'}</button>{/if}
				<button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => update({ caption, visibility }, 'Sharing settings saved.')}>Save settings</button>
				<button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => publish(true)}>New link</button>
				<button class="btn btn-danger btn-sm" onclick={turnOff}>Turn off link</button>
			</div>

			<fieldset class="space-y-2 rounded-md border border-line bg-white p-4" disabled={busy}>
				<legend class="px-1 font-display font-extrabold">Guestbook</legend>
				{#if share.guestbook.blocked}
					<p class="text-sm text-danger">A moderator has closed this guestbook.</p>
				{:else}
					<label class="flex items-start gap-2 text-sm font-bold"><input type="checkbox" class="mt-1" checked={share.guestbook.enabled} onchange={(e) => setBook('enabled', e.currentTarget.checked)} /> Let people leave messages on this picture</label>
					{#if share.guestbook.enabled}
						<div class="space-y-2 pl-6 text-sm">
							<label class="flex items-start gap-2"><input type="checkbox" class="mt-1" checked={share.guestbook.public} onchange={(e) => setBook('public', e.currentTarget.checked)} /> Visitors can read the messages. When off, only you can</label>
							<label class="flex items-start gap-2"><input type="checkbox" class="mt-1" checked={share.guestbook.allowAnonymous} onchange={(e) => setBook('allowAnonymous', e.currentTarget.checked)} /> Allow messages without a name</label>
							<label class="flex items-start gap-2"><input type="checkbox" class="mt-1" checked={share.guestbook.acceptingMessages} onchange={(e) => setBook('acceptingMessages', e.currentTarget.checked)} /> Accept new messages</label>
							{#if bookUrl}<a class="inline-block font-bold underline" href={bookUrl} target="_blank" rel="noopener">Open the guestbook</a>{/if}
						</div>
					{/if}
				{/if}
			</fieldset>
		{:else}
			<button class="btn btn-plum" disabled={busy} onclick={() => publish(true)}>{busy ? 'Creating link' : 'Create link and QR code'}</button>
			<p class="text-sm text-plum-soft">The link lets people see this image and download it. It works for a few days, and you can turn it off at any time.</p>
		{/if}
	{/if}
	<StatusMessage {error} success={notice} />
</section>
