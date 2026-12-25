<script lang="ts">
	let { data } = $props();
	import { formatRetention } from '$lib/format';
</script>

<svelte:head><title>About | Memora</title></svelte:head>

<section class="mx-auto max-w-2xl px-5 py-16">
	<h1 class="text-4xl font-black sm:text-5xl">About Memora</h1>
	<p class="mt-5 text-lg text-plum-soft">
		Memora is an online photobooth. You can take photos by yourself, or invite friends in other places to take photos
		together and end up with one shared frame.
	</p>
	<h2 class="mt-10 text-2xl font-extrabold">Built around privacy</h2>
	<p class="mt-3 text-plum-soft">
		There are no accounts. Memora does not ask for an email address, a phone number or a password, and it does not keep
		visitor profiles. A session is a random private link, and your photos are the only personal content stored.
	</p>
	<p class="mt-3 text-plum-soft">
		{#if data.settings}
			Photos are removed after {formatRetention(data.settings.photoRetentionHours)}. Results you share stay available for
			{data.settings.shareRetentionDays} days. Rooms close after {data.settings.roomExpirationMinutes} minutes without activity.
		{:else}
			Photos, shared results and rooms expire automatically.
		{/if}
	</p>
	<a href="/studio" class="btn btn-plum mt-8">Start a booth</a>
</section>
