<script lang="ts">
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import Icon, { type IconName } from './Icon.svelte';
	import PageHead from './PageHead.svelte';

	// 내 계정에 관한 화면의 공통 틀. PC에서는 왼쪽 메뉴로 오가고, 휴대폰에서는 뒤로 가기를 쓴다.
	let {
		title,
		back,
		backLabel,
		children
	}: { title: string; back?: string; backLabel?: string; children: Snippet } = $props();

	const LINKS: { href: string; label: string; icon: IconName }[] = [
		{ href: resolve('/settings/profile'), label: '프로필', icon: 'user' },
		{ href: resolve('/settings/notifications'), label: '알림', icon: 'bell' },
		{ href: resolve('/orbiters'), label: 'Orbit 관리', icon: 'people' },
		{ href: resolve('/settings/blocks'), label: '차단 관리', icon: 'block' }
	];
</script>

<div class="page medium account">
	<nav aria-label="내 계정">
		{#each LINKS as link (link.href)}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()로 만든 경로 -->
			<a href={link.href} aria-current={page.url.pathname === link.href ? 'page' : undefined}
				><Icon name={link.icon} size={18} />{link.label}</a
			>
		{/each}
	</nav>
	<div class="content">
		<PageHead {title} {back} {backLabel} />
		{@render children()}
	</div>
</div>

<style>
	.account {
		display: grid;
		grid-template-columns: 200px minmax(0, var(--page-narrow));
		align-items: start;
		gap: var(--space-4xl);
	}
	nav {
		display: flex;
		position: sticky;
		top: calc(var(--header-height) + var(--space-xl));
		flex-direction: column;
		gap: 2px;
	}
	nav a {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		min-height: 40px;
		padding: 0 var(--space-sm);
		border-radius: var(--radius-md);
		color: var(--text-secondary);
		font-weight: 600;
	}
	nav a:hover,
	nav a[aria-current] {
		background: var(--surface-hover);
	}
	nav a[aria-current] {
		color: var(--text-primary);
	}
	@media (min-width: 901px) {
		/* 왼쪽 메뉴가 있으므로 뒤로 가기는 필요 없다. */
		.content :global(.page-head .icon-btn) {
			display: none;
		}
		.content :global(.page-head .title) {
			margin-left: 0;
		}
	}
	@media (max-width: 900px) {
		.account {
			grid-template-columns: minmax(0, var(--page-narrow));
			justify-content: center;
		}
		nav {
			display: none;
		}
	}
</style>
