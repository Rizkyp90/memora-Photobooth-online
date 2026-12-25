<script lang="ts">
	import { formatBytes, formatRetention } from '$lib/format';
	import { formatDateTime, sessionName, styleName } from '$lib/gallery';
	let { data } = $props();
	const o = $derived(data.overview);
</script>

<svelte:head><title>Overview | Memora admin</title></svelte:head>

<div class="flex flex-wrap items-start justify-between gap-3">
	<div>
		<h1 class="text-3xl font-black">Overview</h1>
		<p class="mt-1 flex items-center gap-2 text-plum-soft">
			<span class="inline-block h-2.5 w-2.5 rounded-full {data.databaseOk ? 'bg-emerald-500' : 'bg-danger'}" aria-hidden="true"></span>
			{data.databaseOk ? 'Database connected' : 'Database is not reachable'}
		</p>
	</div>
	{#if o?.maintenanceMode}
		<p class="rounded-md bg-butter px-3 py-2 text-sm font-bold">Maintenance mode is on. Visitor actions are blocked.</p>
	{/if}
</div>

{#if o}
	<dl class="mt-6 grid gap-px overflow-hidden rounded-lg border border-line bg-line sm:grid-cols-2 xl:grid-cols-4">
		{#each [
			['Active photo sessions', o.activeSessions.toLocaleString()],
			['Active rooms', o.activeRooms.toLocaleString()],
			['Published templates', o.publishedTemplates.toLocaleString()],
			['Managed assets', o.totalAssets.toLocaleString()],
			['User photo storage', formatBytes(o.userStorageBytes)],
			['Asset storage', formatBytes(o.assetStorageBytes)],
			['Stored sessions', o.totalSessions.toLocaleString()],
			['Waiting for cleanup', o.expiredSessions.toLocaleString()]
		] as [label, value]}
			<div class="bg-white p-5">
				<dt class="text-sm text-plum-soft">{label}</dt>
				<dd class="mt-1 font-display text-3xl font-black">{value}</dd>
			</div>
		{/each}
	</dl>
	<p class="mt-2 text-sm text-plum-soft">
		{o.expiredSessions > 0
			? `${o.expiredSessions} expired ${o.expiredSessions === 1 ? 'session is' : 'sessions are'} waiting for the next retention pass.`
			: 'No expired sessions are waiting to be removed.'}
	</p>

	<div class="mt-8 grid gap-6 xl:grid-cols-2">
		<section>
			<div class="flex items-baseline justify-between gap-3">
				<h2 class="text-xl font-extrabold">Popular templates</h2>
				<a href="/admin/templates" class="text-sm font-bold underline">All templates</a>
			</div>
			{#if o.popularTemplates.length === 0}
				<p class="mt-2 text-plum-soft">No templates have been used yet.</p>
			{:else}
				<ul class="mt-3 divide-y divide-line overflow-hidden rounded-lg border border-line bg-white">
					{#each o.popularTemplates as t (t.id)}
						<li class="flex items-center justify-between gap-3 px-4 py-3">
							<div>
								<p class="font-bold">{t.title}</p>
								<p class="text-sm text-plum-soft">{t.category || 'No category'}{t.published ? '' : ', draft'}</p>
							</div>
							<p class="text-sm font-bold">{t.uses.toLocaleString()} {t.uses === 1 ? 'use' : 'uses'}</p>
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<section>
			<div class="flex items-baseline justify-between gap-3">
				<h2 class="text-xl font-extrabold">Recent sessions</h2>
				<a href="/admin/gallery" class="text-sm font-bold underline">Open gallery</a>
			</div>
			{#if o.recentSessions.length === 0}
				<p class="mt-2 text-plum-soft">No photo sessions have been created yet.</p>
			{:else}
				<ul class="mt-3 divide-y divide-line overflow-hidden rounded-lg border border-line bg-white">
					{#each o.recentSessions as s (s.id)}
						<li class="px-4 py-3">
							<p class="font-bold">{sessionName(s.title, s.kind)}</p>
							<p class="text-sm text-plum-soft">
								{styleName(s.mode)}, {s.photoCount} {s.photoCount === 1 ? 'photo' : 'photos'}, {formatDateTime(s.createdAt)}
								{#if s.expired}<span class="font-bold text-danger"> · expired</span>{/if}
							</p>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	</div>

	<section class="mt-8">
		<h2 class="text-xl font-extrabold">Retention</h2>
		<p class="mt-1 text-sm text-plum-soft">The cleanup job removes expired sessions automatically. Values can be changed in <a href="/admin/settings" class="font-bold underline">Settings</a>.</p>
		<dl class="mt-3 grid max-w-2xl gap-px overflow-hidden rounded-lg border border-line bg-line">
			{#each [
				['Photo sessions', formatRetention(data.settings?.photoRetentionHours ?? 24)],
				['Shared results', `${data.settings?.shareRetentionDays ?? 7} days`],
				['Rooms without activity', `${data.settings?.roomExpirationMinutes ?? 60} minutes`],
				['Largest room', `${data.settings?.maxRoomCapacity ?? 8} people`]
			] as [label, value]}
				<div class="flex justify-between bg-white px-5 py-3"><dt>{label}</dt><dd class="font-bold">{value}</dd></div>
			{/each}
			<div class="flex justify-between bg-white px-5 py-3">
				<dt>Last cleanup</dt>
				<dd class="font-bold">{o.cleanupLastRun ? formatDateTime(o.cleanupLastRun) : 'Not run yet'}</dd>
			</div>
		</dl>
	</section>
{:else}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">The overview could not be loaded. Reload the page to try again.</p>
{/if}
