<script lang="ts">
	import { resolve } from '$app/paths';
	import logo from '$lib/assets/planet.png';

	let { children } = $props();
</script>

<main>
	<a class="logo" href={resolve('/')}><img src={logo} alt="" width="36" height="36" />Planet</a>
	{@render children()}
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: var(--space-lg);
		width: 100%;
		max-width: 440px;
		min-height: 100dvh;
		margin: 0 auto;
		padding: clamp(var(--space-xl), 12vh, 120px) var(--space-md) var(--space-xl);
	}
	.logo {
		display: flex;
		align-items: center;
		align-self: center;
		gap: var(--space-xs);
		font-size: 1.5rem;
		font-weight: 700;
		letter-spacing: -0.02em;
	}
</style>
