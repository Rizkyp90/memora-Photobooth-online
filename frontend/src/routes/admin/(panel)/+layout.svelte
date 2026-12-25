<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { setCsrf } from '$lib/admin/client';
	import Logo from '$lib/components/Logo.svelte';

	let { data, children } = $props();

	const sections = [
		['/admin', 'Overview'], ['/admin/categories', 'Categories'], ['/admin/backdrops', 'Backdrops'],
		['/admin/stickers', 'Stickers'], ['/admin/frames', 'Frames'], ['/admin/templates', 'Templates'],
		['/admin/filters', 'Filters'], ['/admin/fonts', 'Fonts'], ['/admin/guestbooks', 'Guestbooks']
	];
	// Sections that arrive in later phases are shown disabled so nothing looks clickable that is not.
	const upcoming = [['Rooms', 'phase 8'], ['Gallery', 'phase 8'], ['Settings', 'phase 8']];
	const current = (href: string) => (href === '/admin' ? page.url.pathname === href : page.url.pathname.startsWith(href));

	$effect.pre(() => setCsrf(data.admin.csrfToken));

	let signingOut = $state(false);
	async function logout() {
		signingOut = true;
		try {
			await fetch('/api/admin/logout', { method: 'POST', headers: { 'X-CSRF-Token': data.admin.csrfToken } });
		} finally {
			await goto('/admin/login', { invalidateAll: true });
		}
	}
</script>

<div class="min-h-screen lg:grid lg:grid-cols-[240px_1fr]">
	<aside class="border-b border-line bg-white lg:border-b-0 lg:border-r">
		<div class="flex items-center justify-between gap-3 px-4 py-3 lg:block lg:px-5 lg:py-5">
			<Logo class="h-9" />
			<p class="text-sm text-plum-soft lg:mt-3">Signed in as <strong class="text-plum">{data.admin.username}</strong></p>
		</div>
		<nav aria-label="Admin" class="flex gap-1 overflow-x-auto px-3 pb-3 lg:block lg:space-y-0.5 lg:pb-5">
			{#each sections as [href, name]}
				<a {href} aria-current={current(href) ? 'page' : undefined} class="whitespace-nowrap rounded-md px-3 py-2 font-bold hover:bg-blush aria-[current=page]:bg-pink/50 lg:block">{name}</a>
			{/each}
			{#each upcoming as [name, phase]}
				<span aria-disabled="true" class="flex items-center justify-between gap-3 whitespace-nowrap rounded-md px-3 py-2 text-mauve">
					{name}<span class="hidden text-xs lg:inline">{phase}</span>
				</span>
			{/each}
		</nav>
		<div class="hidden px-5 pb-5 lg:block">
			<button class="btn btn-ghost w-full" onclick={logout} disabled={signingOut}>{signingOut ? 'Signing out' : 'Sign out'}</button>
		</div>
	</aside>

	<div class="px-5 py-6 lg:px-10 lg:py-8">
		<div class="mb-4 flex justify-end lg:hidden">
			<button class="btn btn-ghost" onclick={logout} disabled={signingOut}>Sign out</button>
		</div>
		{@render children()}
	</div>
</div>
