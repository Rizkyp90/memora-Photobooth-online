<script lang="ts">
	import Scene from './Scene.svelte';
</script>

<!-- Decorative composition. Illustrations only, no real photos or people. -->
<div class="relative mx-auto h-[440px] w-full max-w-[460px] sm:h-[540px] sm:max-w-[540px]" aria-hidden="true">
	<div class="absolute inset-x-[6%] bottom-[2%] top-[8%] rounded-[46%_54%_50%_50%/55%_45%_55%_45%] bg-blush"></div>

	<!-- photo strip -->
	<div class="absolute left-[2%] top-[4%] w-[33%] -rotate-[5deg] bg-white p-[3%] shadow-paper">
		<div class="washi absolute -top-3 left-[12%] h-5 w-[55%] -rotate-[9deg]"></div>
		<div class="flex flex-col gap-[3%]">
			{#each [0, 1, 2, 3] as i}
				<div class="aspect-[4/3] overflow-hidden"><Scene variant={i} friends={3} /></div>
			{/each}
		</div>
		<p class="mt-1 text-center font-hand text-sm text-plum-soft sm:text-base">memora</p>
	</div>

	<!-- polaroid -->
	<div class="absolute right-[1%] top-[12%] w-[58%] rotate-[4deg] bg-white p-[3.5%] pb-[16%] shadow-lift">
		<div class="aspect-[1/1.05] overflow-hidden"><Scene variant={4} friends={1} /></div>
		<p class="absolute inset-x-0 bottom-[4%] text-center font-hand text-2xl font-bold sm:text-4xl">Good vibes</p>
	</div>

	<!-- note -->
	<div class="absolute bottom-[3%] right-[3%] w-[40%] rotate-[-4deg] bg-butter/70 px-3 py-3 shadow-paper">
		<p class="font-hand text-xl font-bold leading-5 sm:text-3xl sm:leading-7">Better<br />together</p>
	</div>

	<svg class="absolute right-[4%] top-[2%] w-[9%] rotate-12 text-butter" viewBox="0 0 24 24" fill="currentColor"><path d="M12 1.5l2.9 6.6 7.1.7-5.4 4.8 1.6 7-6.2-3.7-6.2 3.7 1.6-7L2 8.8l7.1-.7z" /></svg>
	<svg class="absolute bottom-[14%] left-[40%] w-[7%] -rotate-12 text-butter" viewBox="0 0 24 24" fill="currentColor"><path d="M12 1.5l2.9 6.6 7.1.7-5.4 4.8 1.6 7-6.2-3.7-6.2 3.7 1.6-7L2 8.8l7.1-.7z" /></svg>
	<svg class="absolute left-[44%] top-[1%] w-[7%] text-rose" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="M12 20.5C5 15.2 3 11.8 3 8.8 3 6.2 5 4.5 7.2 4.5c1.9 0 3.7 1.1 4.8 3 1.1-1.9 2.9-3 4.8-3C19 4.5 21 6.2 21 8.8c0 3-2 6.4-9 11.7z" /></svg>
</div>
