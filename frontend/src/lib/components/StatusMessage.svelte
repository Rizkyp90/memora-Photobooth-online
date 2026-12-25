<script lang="ts">
	let { error = '', success = '' }: { error?: string; success?: string } = $props();
</script>

{#if error}
	<p role="alert" class="rounded-md bg-blush px-3 py-2 text-sm font-semibold text-danger">{error}</p>
{:else if success}
	<p role="status" class="rounded-md bg-mint px-3 py-2 text-sm font-semibold">{success}</p>
{/if}
