<script lang="ts">
	import { toast } from '$lib/state/toast.svelte';
	import Icon from './Icon.svelte';
</script>

<!-- 영역이 먼저 있어야 화면 낭독기가 바뀐 내용을 읽는다. -->
<div class="region" role="status">
	{#if toast.message}
		<p><Icon name="check" size={18} />{toast.message}</p>
	{/if}
</div>

<style>
	.region {
		position: fixed;
		inset: auto 0 calc(var(--tabbar-height) + var(--space-lg));
		z-index: var(--z-modal);
		display: flex;
		justify-content: center;
		padding: 0 var(--space-md);
		pointer-events: none;
	}
	p {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
		padding: var(--space-sm) var(--space-md);
		background: var(--text-primary);
		border-radius: var(--radius-md);
		box-shadow: var(--shadow-lg);
		color: var(--text-on-dark);
		font-size: 0.875rem;
		font-weight: 600;
	}
	p :global(svg) {
		flex-shrink: 0;
		color: var(--planet-primary);
	}
</style>
