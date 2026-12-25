<script lang="ts">
	import type { Person } from '$lib/rooms/api';
	type Props = { people: Person[]; capacity?: number; per: number; showProgress?: boolean; canRemove?: boolean; onremove?: (p: Person) => void };
	let { people, capacity = 0, per, showProgress = false, canRemove = false, onremove }: Props = $props();

	const label = (p: Person) => {
		if (!p.online) return 'Disconnected';
		return { waiting: 'Not ready', ready: 'Ready', capturing: showProgress ? `${p.photos} of ${per} photos` : 'Taking photos', submitted: 'Submitted', completed: 'Done' }[p.status];
	};
	const tone = (p: Person) => (!p.online ? 'bg-peach text-plum' : p.status === 'ready' || p.status === 'submitted' || p.status === 'completed' ? 'bg-mint text-plum' : 'bg-butter/70 text-plum');
	const empty = $derived(Math.max(0, capacity - people.length));
</script>

<ul class="grid gap-2 sm:grid-cols-2" aria-label="People in the room">
	{#each people as p (p.id)}
		<li class="flex items-center gap-3 rounded-md border-2 bg-white p-3 {p.isMe ? 'border-plum' : 'border-line'}">
			<span class="grid h-10 w-10 shrink-0 place-items-center rounded-full bg-pink font-display text-lg font-black" aria-hidden="true">{p.name.slice(0, 1).toUpperCase()}</span>
			<div class="min-w-0 flex-1">
				<p class="truncate font-extrabold">{p.name}{#if p.isMe}<span class="font-normal text-plum-soft"> (you)</span>{/if}</p>
				<p class="flex flex-wrap items-center gap-1.5 text-xs">
					{#if p.host}<span class="rounded bg-lavender px-1.5 py-0.5 font-bold">Host</span>{/if}
					<span class="rounded px-1.5 py-0.5 font-bold {tone(p)}">{label(p)}</span>
				</p>
			</div>
			{#if canRemove && !p.host && !p.isMe}<button class="btn btn-ghost btn-sm" aria-label="Remove {p.name}" onclick={() => onremove?.(p)}>Remove</button>{/if}
		</li>
	{/each}
	{#each Array(empty) as _, i}
		<li class="flex items-center gap-3 rounded-md border-2 border-dashed border-line bg-white/60 p-3 text-plum-soft">
			<span class="grid h-10 w-10 place-items-center rounded-full border-2 border-dashed border-line" aria-hidden="true">{people.length + i + 1}</span>
			<span class="text-sm">Waiting for a friend</span>
		</li>
	{/each}
</ul>
