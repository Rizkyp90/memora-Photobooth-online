<script lang="ts">
	let { variant = 'full', class: cls = 'h-10' }: { variant?: 'full' | 'icon'; class?: string } = $props();
</script>

<a href="/" class="inline-flex items-center" aria-label="Memora home">
	{#if variant === 'icon'}
		<img src="/brand/memora-icon.png" alt="Memora" class="w-auto {cls}" />
	{:else}
		<img src="/brand/memora-logo-full.png" alt="Memora" class="w-auto {cls}" />
	{/if}
</a>
