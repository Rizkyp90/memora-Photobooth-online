<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { untrack } from 'svelte';
	import { adminApi } from '$lib/admin/client';
	import { formatBytes } from '$lib/format';
	import { formatDateTime } from '$lib/gallery';
	import StatusMessage from '$lib/components/StatusMessage.svelte';
	import type { AdminSettings, CleanupReport } from '$lib/types';

	let { data } = $props();

	const s = untrack(() => data.settings);
	let appName = $state(s?.appName ?? 'Memora');
	let tagline = $state(s?.tagline ?? '');
	let photoRetentionHours = $state(s?.photoRetentionHours ?? 24);
	let shareRetentionDays = $state(s?.shareRetentionDays ?? 7);
	let roomExpirationMinutes = $state(s?.roomExpirationMinutes ?? 60);
	let maxRoomCapacity = $state(s?.maxRoomCapacity ?? 8);
	let uploadMb = $state(s ? Math.round((s.maxUploadBytes / 1048576) * 100) / 100 : 10);
	let formats = $state<string[]>(s?.allowedImageFormats ?? ['jpeg', 'png', 'webp']);
	let visibility = $state(s?.defaultShareVisibility ?? 'public');
	let maintenance = $state(s?.maintenanceMode ?? false);

	let error = $state('');
	let success = $state('');
	let busy = $state(false);
	let running = $state(false);
	let report = $state<CleanupReport | null>(null);

	const formatOptions = [['jpeg', 'JPEG'], ['png', 'PNG'], ['webp', 'WebP']];

	function apply(next: AdminSettings) {
		appName = next.appName;
		tagline = next.tagline;
		photoRetentionHours = next.photoRetentionHours;
		shareRetentionDays = next.shareRetentionDays;
		roomExpirationMinutes = next.roomExpirationMinutes;
		maxRoomCapacity = next.maxRoomCapacity;
		uploadMb = Math.round((next.maxUploadBytes / 1048576) * 100) / 100;
		formats = next.allowedImageFormats;
		visibility = next.defaultShareVisibility;
		maintenance = next.maintenanceMode;
	}

	async function save(e: SubmitEvent) {
		e.preventDefault();
		error = ''; success = '';
		if (formats.length === 0) { error = 'Keep at least one image format.'; return; }
		busy = true;
		const r = await adminApi.patch<AdminSettings>('/settings', {
			appName,
			tagline,
			photoRetentionHours: Number(photoRetentionHours),
			shareRetentionDays: Number(shareRetentionDays),
			roomExpirationMinutes: Number(roomExpirationMinutes),
			maxRoomCapacity: Number(maxRoomCapacity),
			maxUploadBytes: Math.round(Number(uploadMb) * 1048576),
			allowedImageFormats: formats,
			defaultShareVisibility: visibility,
			maintenanceMode: maintenance
		});
		busy = false;
		if (!r.ok) { error = r.message; return; }
		apply(r.data);
		success = 'Settings saved.';
		await invalidateAll();
	}

	async function runCleanup() {
		error = ''; success = ''; running = true;
		const r = await adminApi.post<CleanupReport>('/cleanup/run', {});
		running = false;
		if (!r.ok) { error = r.message; return; }
		report = r.data;
		success = `Cleanup done. ${r.data.sessions} sessions, ${r.data.rooms} rooms and ${r.data.shares} links removed, ${r.data.files} files deleted.`;
		await invalidateAll();
	}

	function toggleFormat(key: string) {
		formats = formats.includes(key) ? formats.filter((f) => f !== key) : [...formats, key];
	}
</script>

<svelte:head><title>Settings | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Settings</h1>
<p class="mt-1 max-w-2xl text-plum-soft">Branding, retention and limits apply at once. Visitor sessions already open keep their own expiry.</p>

<div class="mt-4 max-w-2xl space-y-3"><StatusMessage {error} {success} /></div>

{#if !s}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">Settings could not be loaded. Reload the page.</p>
{:else}
	<form onsubmit={save} class="mt-6 grid max-w-3xl gap-6">
		<section class="rounded-lg border border-line bg-white p-5">
			<h2 class="text-lg font-extrabold">Branding</h2>
			<div class="mt-3 grid gap-4 sm:grid-cols-2">
				<div><label class="label" for="appName">Site name</label><input id="appName" class="field" bind:value={appName} maxlength="40" required /></div>
				<div><label class="label" for="tagline">Tagline</label><input id="tagline" class="field" bind:value={tagline} maxlength="120" /></div>
			</div>
		</section>

		<section class="rounded-lg border border-line bg-white p-5">
			<h2 class="text-lg font-extrabold">Retention</h2>
			<p class="mt-1 text-sm text-plum-soft">The cleanup job removes sessions, links and rooms after these times. Active sessions are never touched.</p>
			<div class="mt-3 grid gap-4 sm:grid-cols-2">
				<div><label class="label" for="photoRetention">Photos kept for (hours)</label><input id="photoRetention" type="number" min="1" max="720" class="field" bind:value={photoRetentionHours} required /></div>
				<div><label class="label" for="shareRetention">Shared results kept for (days)</label><input id="shareRetention" type="number" min="1" max="365" class="field" bind:value={shareRetentionDays} required /></div>
				<div><label class="label" for="roomExpiration">Rooms expire after idle (minutes)</label><input id="roomExpiration" type="number" min="5" max="1440" class="field" bind:value={roomExpirationMinutes} required /></div>
				<div><label class="label" for="maxCapacity">Largest room</label>
					<select id="maxCapacity" class="field" bind:value={maxRoomCapacity}>
						{#each [2, 4, 8] as n}<option value={n}>{n} people</option>{/each}
					</select></div>
			</div>
		</section>

		<section class="rounded-lg border border-line bg-white p-5">
			<h2 class="text-lg font-extrabold">Uploads</h2>
			<div class="mt-3 grid gap-4 sm:grid-cols-2">
				<div><label class="label" for="uploadMb">Largest upload (MB)</label><input id="uploadMb" type="number" min="0.25" max="50" step="0.25" class="field" bind:value={uploadMb} required /></div>
				<fieldset>
					<legend class="label">Accepted image formats</legend>
					<div class="flex flex-wrap gap-4 pt-1">
						{#each formatOptions as [key, label]}
							<label class="flex items-center gap-2 text-sm font-bold">
								<input type="checkbox" checked={formats.includes(key)} onchange={() => toggleFormat(key)} /> {label}
							</label>
						{/each}
					</div>
				</fieldset>
			</div>
			<p class="mt-3 text-sm text-plum-soft">Photos are re-encoded to JPEG on the server, so the setting controls what visitors may upload. Current limit: {formatBytes(Math.round(Number(uploadMb) * 1048576))}.</p>
		</section>

		<section class="rounded-lg border border-line bg-white p-5">
			<h2 class="text-lg font-extrabold">Sharing</h2>
			<div class="mt-3 max-w-xs">
				<label class="label" for="visibility">Default new link</label>
				<select id="visibility" class="field" bind:value={visibility}>
					<option value="public">Public</option>
					<option value="private">Private, owners only</option>
				</select>
			</div>
			<p class="mt-2 text-sm text-plum-soft">This defaults the create link dialog. Owners can always change a single link.</p>
		</section>

		<section class="rounded-lg border border-line bg-white p-5">
			<h2 class="text-lg font-extrabold">Maintenance mode</h2>
			<label class="mt-2 flex items-start gap-3">
				<input type="checkbox" class="mt-1" bind:checked={maintenance} />
				<span><strong>Pause visitor actions</strong><br /><span class="text-sm text-plum-soft">Pages stay readable. Starting sessions, uploading photos, joining rooms and guestbook messages are refused until this is turned off. The admin dashboard keeps working.</span></span>
			</label>
		</section>

		<div><button class="btn btn-plum" disabled={busy}>{busy ? 'Saving' : 'Save settings'}</button></div>
	</form>

	<section class="mt-10 max-w-3xl rounded-lg border border-line bg-white p-5">
		<h2 class="text-lg font-extrabold">Retention cleanup</h2>
		{#if data.cleanup}
			<dl class="mt-3 grid gap-px overflow-hidden rounded-md border border-line bg-line sm:grid-cols-3">
				{#each [
					['Expired sessions', data.cleanup.pendingSessions],
					['Rooms past cleanup', data.cleanup.pendingRooms],
					['Old share links', data.cleanup.pendingShares]
				] as [label, value]}
					<div class="bg-white p-3"><dt class="text-sm text-plum-soft">{label}</dt><dd class="font-display text-2xl font-black">{value}</dd></div>
				{/each}
			</dl>
			<p class="mt-3 text-sm text-plum-soft">
				Runs every {data.cleanup.intervalMinutes} minutes after startup. Last run:
				{data.cleanup.lastRun ? formatDateTime(data.cleanup.lastRun) : 'not yet'}.
				{#if data.cleanup.lastReport}
					That pass removed {data.cleanup.lastReport.files} files and {data.cleanup.lastReport.sessions} sessions.
				{/if}
			</p>
		{:else}
			<p class="mt-2 text-sm text-plum-soft">Cleanup status could not be loaded.</p>
		{/if}
		<div class="mt-4 flex flex-wrap items-center gap-3">
			<button class="btn btn-ghost" onclick={runCleanup} disabled={running}>{running ? 'Running cleanup' : 'Run cleanup now'}</button>
			<span class="text-sm text-plum-soft">Deletes only content that is past its retention time.</span>
		</div>
		{#if report}
			<p class="mt-3 text-sm text-plum-soft">
				Last manual pass: {report.sessions} sessions, {report.rooms} rooms, {report.shares} links, {report.files} files, {report.errors} errors.
			</p>
		{/if}
	</section>
{/if}
