<script lang="ts">
	import { formatBytes, formatRetention } from '$lib/format';
	let { data } = $props();
	const o = $derived(data.overview);
</script>

<svelte:head><title>Overview | Memora admin</title></svelte:head>

<h1 class="text-3xl font-black">Overview</h1>
<p class="mt-1 flex items-center gap-2 text-plum-soft">
	<span class="inline-block h-2.5 w-2.5 rounded-full {data.databaseOk ? 'bg-emerald-500' : 'bg-danger'}" aria-hidden="true"></span>
	{data.databaseOk ? 'Database connected' : 'Database is not reachable'}
</p>

{#if o}
	<dl class="mt-6 grid gap-px overflow-hidden rounded-lg border border-line bg-line sm:grid-cols-2 xl:grid-cols-3">
		{#each [
			['Active photo sessions', o.activeSessions.toLocaleString()],
			['Active rooms', o.activeRooms.toLocaleString()],
			['Published templates', o.publishedTemplates.toLocaleString()],
			['Managed assets', o.totalAssets.toLocaleString()],
			['User photo storage', formatBytes(o.userStorageBytes)],
			['Asset storage', formatBytes(o.assetStorageBytes)]
		] as [label, value]}
			<div class="bg-white p-5">
				<dt class="text-sm text-plum-soft">{label}</dt>
				<dd class="mt-1 font-display text-3xl font-black">{value}</dd>
			</div>
		{/each}
	</dl>
{:else}
	<p role="alert" class="mt-6 rounded-md bg-blush p-4 font-semibold text-danger">The overview could not be loaded. Reload the page to try again.</p>
{/if}

{#if data.settings}
	<h2 class="mt-10 text-xl font-extrabold">Current retention</h2>
	<p class="mt-1 text-sm text-plum-soft">Read only for now. Editing settings arrives in phase 8.</p>
	<dl class="mt-3 grid max-w-xl gap-px overflow-hidden rounded-lg border border-line bg-line">
		{#each [
			['Photo sessions', formatRetention(data.settings.photoRetentionHours)],
			['Shared results', `${data.settings.shareRetentionDays} days`],
			['Rooms without activity', `${data.settings.roomExpirationMinutes} minutes`],
			['Largest room', `${data.settings.maxRoomCapacity} people`]
		] as [label, value]}
			<div class="flex justify-between bg-white px-5 py-3"><dt>{label}</dt><dd class="font-bold">{value}</dd></div>
		{/each}
	</dl>
{/if}
