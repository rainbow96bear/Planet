<script lang="ts">
	import '../app.css';
	import favicon from '$lib/assets/favicon.png';
	import { navigating } from '$app/state';

	let { children } = $props();
</script>

<svelte:head>
	<title>Planet</title>
	<link rel="icon" href={favicon} />
</svelte:head>

{#if navigating.to}<div class="progress" role="status" aria-label="불러오는 중"></div>{/if}

{@render children()}

<style>
	.progress {
		position: fixed;
		inset: 0 0 auto;
		z-index: var(--z-modal);
		height: 3px;
		background: var(--planet-primary);
		/* 금방 끝나는 이동에서는 보이지 않도록 조금 늦게 나타난다. */
		animation: progress 6s 150ms ease-out both;
		transform-origin: left;
	}
	@keyframes progress {
		from {
			transform: scaleX(0);
		}
		to {
			transform: scaleX(0.95);
		}
	}
</style>
