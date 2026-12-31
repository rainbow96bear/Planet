<script lang="ts">
	import { resolve } from '$app/paths';
</script>

<nav aria-label="약관과 정책">
	<a href={resolve('/terms')}>이용약관</a>
	<a href={resolve('/privacy')}><b>개인정보 처리방침</b></a>
</nav>

<style>
	nav {
		display: flex;
		justify-content: center;
		gap: var(--space-md);
		font-size: 0.8125rem;
	}
	a {
		display: inline-flex;
		align-items: center;
		min-height: var(--tap);
		color: var(--text-secondary);
	}
	@media (hover: hover) {
		a:hover {
			color: var(--text-primary);
			text-decoration: underline;
		}
	}
</style>
