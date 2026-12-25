<script lang="ts">
	import Logo from './Logo.svelte';
	import { formatRetention } from '$lib/format';
	import type { PublicSettings } from '$lib/types';
	let { settings }: { settings: PublicSettings | null } = $props();
</script>

<footer class="mt-20 border-t border-line bg-white/60">
	<div class="mx-auto grid max-w-6xl gap-8 px-5 py-10 md:grid-cols-[1.2fr_1fr_1fr]">
		<div>
			<Logo class="h-11" />
			<p class="mt-3 font-hand text-2xl text-plum-soft">Keep Your Little Moments.</p>
		</div>
		<nav aria-label="Footer">
			<ul class="space-y-2 font-semibold">
				<li><a class="hover:underline" href="/studio">Studio</a></li>
				<li><a class="hover:underline" href="/templates">Templates</a></li>
				<li><a class="hover:underline" href="/gallery">Gallery</a></li>
				<li><a class="hover:underline" href="/about">About</a></li>
			</ul>
		</nav>
		<div class="text-sm text-plum-soft">
			<p class="font-semibold text-plum">No account needed.</p>
			<p class="mt-1">
				{#if settings}
					Photos are removed after {formatRetention(settings.photoRetentionHours)}. Shared results stay for {settings.shareRetentionDays} days.
				{:else}
					Photos are temporary and removed automatically.
				{/if}
			</p>
			<p class="mt-4"><a class="underline-offset-2 hover:underline" href="/admin">Admin</a></p>
		</div>
	</div>
</footer>
