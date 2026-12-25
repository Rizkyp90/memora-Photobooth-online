<script lang="ts">
	import Navbar from '$lib/components/Navbar.svelte';
	import Footer from '$lib/components/Footer.svelte';
	let { data, children } = $props();
</script>

<a href="#main" class="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:z-50 focus:rounded-md focus:bg-white focus:p-3">Skip to content</a>
{#if data.settings?.maintenanceMode}
	<p role="status" class="bg-butter px-4 py-2 text-center text-sm font-bold">Memora is in maintenance mode. You can look around, but new sessions, rooms and messages are paused for now.</p>
{/if}
<Navbar />
<main id="main">
	{@render children()}
</main>
<Footer settings={data.settings} />
