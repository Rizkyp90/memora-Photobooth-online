<script lang="ts">
	import { goto } from '$app/navigation';
	import Logo from '$lib/components/Logo.svelte';

	let username = $state('');
	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		if (!username.trim() || !password) {
			error = 'Enter your username and password.';
			return;
		}
		busy = true;
		try {
			const res = await fetch('/api/admin/login', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ username: username.trim(), password })
			});
			const body = await res.json().catch(() => null);
			if (!res.ok) {
				error = body?.error?.message ?? 'Sign in failed. Try again.';
				return;
			}
			await goto('/admin', { invalidateAll: true });
		} catch {
			error = 'The server is not reachable. Check your connection and try again.';
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Admin sign in | Memora</title></svelte:head>

<main class="grid min-h-screen place-items-center px-5">
	<div class="w-full max-w-sm">
		<div class="mb-6 flex justify-center"><Logo class="h-12" /></div>
		<form onsubmit={submit} class="space-y-4 rounded-lg border border-line bg-white p-6 shadow-paper" novalidate>
			<h1 class="text-2xl font-black">Admin sign in</h1>

			{#if error}
				<p role="alert" class="rounded-md bg-blush px-3 py-2 text-sm font-semibold text-danger">{error}</p>
			{/if}

			<div>
				<label for="username" class="mb-1 block text-sm font-bold">Username</label>
				<input id="username" bind:value={username} autocomplete="username" maxlength="64" required
					class="w-full rounded-md border border-line bg-cream px-3 py-2.5" />
			</div>
			<div>
				<label for="password" class="mb-1 block text-sm font-bold">Password</label>
				<input id="password" type="password" bind:value={password} autocomplete="current-password" maxlength="128" required
					class="w-full rounded-md border border-line bg-cream px-3 py-2.5" />
			</div>

			<button class="btn btn-plum w-full disabled:opacity-60" disabled={busy}>{busy ? 'Signing in' : 'Sign in'}</button>
		</form>
	</div>
</main>
