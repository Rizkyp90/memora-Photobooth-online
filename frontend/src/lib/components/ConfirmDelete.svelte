<script lang="ts">
	let { onconfirm, label = 'Delete', confirmLabel = 'Yes, delete', disabled = false }: { onconfirm: () => void; label?: string; confirmLabel?: string; disabled?: boolean } = $props();
	let asking = $state(false);
</script>

{#if asking}
	<span class="inline-flex gap-2">
		<button type="button" class="btn btn-danger btn-sm" {disabled} onclick={() => { asking = false; onconfirm(); }}>{confirmLabel}</button>
		<button type="button" class="btn btn-ghost btn-sm" onclick={() => (asking = false)}>Cancel</button>
	</span>
{:else}
	<button type="button" class="btn btn-ghost btn-sm" {disabled} onclick={() => (asking = true)}>{label}</button>
{/if}
