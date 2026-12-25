<script lang="ts">
	// Illustrated stand in for a photo. Used only as decoration in the hero.
	let { variant = 0, friends = 3 }: { variant?: number; friends?: number } = $props();

	const backdrops = ['#FFE4EC', '#DCCBFA', '#FFE49A', '#D8EBDD', '#FFDCCB'];
	const skins = ['#FFD9C2', '#F2C4A0', '#E8B28A'];
	const hairs = ['#392936', '#6B4A3A', '#2B2330'];
	const shirts = ['#F8C9D8', '#DCCBFA', '#D8EBDD', '#FFFFFF'];

	const layouts: Record<number, { x: number; y: number; s: number }[]> = {
		1: [{ x: 60, y: 44, s: 1.5 }],
		2: [
			{ x: 42, y: 48, s: 1.05 },
			{ x: 80, y: 48, s: 1.05 }
		],
		3: [
			{ x: 26, y: 50, s: 0.9 },
			{ x: 60, y: 46, s: 1 },
			{ x: 94, y: 50, s: 0.9 }
		]
	};
	const people = $derived(
		layouts[friends].map((p, i) => ({
			...p,
			skin: skins[(variant + i) % 3],
			hair: hairs[(variant * 2 + i) % 3],
			shirt: shirts[(variant + i * 2) % 4]
		}))
	);
</script>

<svg viewBox="0 0 120 90" class="block h-full w-full" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
	<rect width="120" height="90" fill={backdrops[variant % backdrops.length]} />
	{#if friends === 1}
		<circle cx="22" cy="20" r="9" fill="#FFE49A" />
		<path d="M70 18c0-6 10-8 13-2 6-3 12 2 9 7H72c-3 0-4-3-2-5z" fill="#fff" opacity=".85" />
	{/if}
	{#each people as p}
		<g transform="translate({p.x} {p.y}) scale({p.s})">
			<ellipse cx="0" cy="34" rx="21" ry="17" fill={p.shirt} />
			<circle cx="0" cy="0" r="15" fill={p.skin} />
			<path d="M-16 -1C-19 -22 19 -22 16 -1C13 -9 6 -12 -2 -10C-9 -9 -14 -6 -16 -1Z" fill={p.hair} />
			<circle cx="-5.5" cy="3" r="1.7" fill="#392936" />
			<circle cx="5.5" cy="3" r="1.7" fill="#392936" />
			<circle cx="-9.5" cy="8" r="2.6" fill="#F8C9D8" opacity=".85" />
			<circle cx="9.5" cy="8" r="2.6" fill="#F8C9D8" opacity=".85" />
			<path d="M-3.5 8.5Q0 12 3.5 8.5" stroke="#392936" stroke-width="1.5" fill="none" stroke-linecap="round" />
		</g>
	{/each}
</svg>
