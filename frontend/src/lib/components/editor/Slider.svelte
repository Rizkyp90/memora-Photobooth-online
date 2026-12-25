<script lang="ts">
	type Props = { label: string; value: number; min: number; max: number; step?: number; oninput: (v: number) => void; oncommit: () => void };
	let { label, value, min, max, step = 1, oninput, oncommit }: Props = $props();
</script>

<div>
	<div class="label flex justify-between"><span>{label}</span><span class="font-normal text-plum-soft">{Math.round(value * 100) / 100}</span></div>
	<input type="range" {min} {max} {step} {value} aria-label={label} class="w-full accent-rose" oninput={(e) => oninput(+e.currentTarget.value)} onchange={oncommit} />
</div>
