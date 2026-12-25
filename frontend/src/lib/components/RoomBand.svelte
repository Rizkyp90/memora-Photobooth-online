<script lang="ts">
	let { minutes }: { minutes: number | null } = $props();
	const sizes = [2, 4, 8];
</script>

<section class="mx-auto max-w-6xl px-5 pt-16" aria-labelledby="room-title">
	<div class="grid items-center gap-8 rounded-lg bg-lavender/50 p-6 sm:p-10 md:grid-cols-[1.1fr_1fr]">
		<div>
			<h2 id="room-title" class="text-3xl font-black">Different places, one frame</h2>
			<p class="mt-3 max-w-md text-plum-soft">
				Create a room, share the code, and let everyone take their own photos from their own device. The host then
				combines them into a single photo strip.
				{#if minutes}Rooms close after {minutes} minutes without activity.{/if}
			</p>
			<a href="/room/create" class="btn btn-plum mt-6">Create a room</a>
		</div>
		<ul class="flex items-end justify-center gap-4" aria-label="Room sizes">
			{#each sizes as n}
				<li class="rounded-md bg-white p-3 shadow-paper">
					<div class="grid gap-1.5 {n === 2 ? 'grid-cols-2' : n === 4 ? 'grid-cols-2' : 'grid-cols-4'}" aria-hidden="true">
						{#each Array(n) as _, i}
							<span class="h-5 w-5 rounded-sm {['bg-pink', 'bg-butter', 'bg-mint', 'bg-peach'][i % 4]}"></span>
						{/each}
					</div>
					<p class="mt-2 text-center text-sm font-extrabold">{n} people</p>
				</li>
			{/each}
		</ul>
	</div>
</section>
