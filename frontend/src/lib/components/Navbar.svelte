<script lang="ts">
	import { page } from '$app/state';
	import Logo from './Logo.svelte';

	const links = [
		{ href: '/studio', label: 'Studio' },
		{ href: '/templates', label: 'Templates' },
		{ href: '/gallery', label: 'Gallery' },
		{ href: '/about', label: 'About' }
	];
	let open = $state(false);
	const active = (href: string) => page.url.pathname === href || page.url.pathname.startsWith(href + '/');
</script>

<header class="border-b border-line bg-cream">
	<div class="mx-auto flex max-w-6xl items-center justify-between gap-4 px-5 py-3">
		<Logo class="h-10" />

		<nav aria-label="Main" class="hidden items-center gap-1 md:flex">
			{#each links as l}
				<a
					href={l.href}
					aria-current={active(l.href) ? 'page' : undefined}
					class="rounded-md px-4 py-2 font-display text-[0.95rem] font-extrabold transition-colors hover:bg-blush aria-[current=page]:bg-pink/60"
					>{l.label}</a
				>
			{/each}
		</nav>

		<div class="flex items-center gap-2">
			<a href="/studio" class="btn btn-plum hidden sm:inline-flex">Start a booth</a>
			<button
				class="btn btn-ghost md:hidden"
				aria-expanded={open}
				aria-controls="mobile-nav"
				onclick={() => (open = !open)}
			>
				{open ? 'Close' : 'Menu'}
			</button>
		</div>
	</div>

	{#if open}
		<nav id="mobile-nav" aria-label="Main" class="border-t border-line px-5 pb-4 md:hidden">
			<ul class="flex flex-col py-2">
				{#each links as l}
					<li>
						<a
							href={l.href}
							onclick={() => (open = false)}
							aria-current={active(l.href) ? 'page' : undefined}
							class="block rounded-md px-3 py-3 font-display text-lg font-extrabold aria-[current=page]:bg-pink/60">{l.label}</a
						>
					</li>
				{/each}
			</ul>
			<a href="/studio" class="btn btn-plum w-full">Start a booth</a>
		</nav>
	{/if}
</header>
