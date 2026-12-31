<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import logo from '$lib/assets/planet.png';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import NotificationBell from '$lib/components/NotificationBell.svelte';
	import LegalLinks from '$lib/components/LegalLinks.svelte';
	import Toast from '$lib/components/Toast.svelte';
	import { push } from '$lib/state/push.svelte';
	import { refreshUnread, unread } from '$lib/state/unread.svelte';
	import { loginPath } from '$lib/utils/login';

	let { children } = $props();

	const user = $derived(page.data.user);
	const path = $derived(page.url.pathname);
	const profilePath = $derived(
		user ? resolve('/(app)/@[username]', { username: user.username }) : ''
	);
	const current = (href: string) => (path === href ? 'page' : undefined);

	let query = $state('');

	function handleSearch(e: SubmitEvent) {
		e.preventDefault();
		if (!query.trim()) return;
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()한 경로에 쿼리만 덧붙임
		goto(`${resolve('/search')}?q=${encodeURIComponent(query.trim())}`);
	}

	// 로그인하거나 로그아웃할 때마다 이 기기의 푸시 구독을 계정에 맞춘다.
	const userId = $derived(user?.id);
	$effect(() => {
		push.sync(!!userId);
	});

	// 화면이 보일 때만 안 읽은 알림 수를 확인한다.
	$effect(() => {
		if (!user?.id) {
			unread.count = 0;
			return;
		}
		const check = () => {
			if (!document.hidden) refreshUnread();
		};
		check();
		const timer = setInterval(check, 30_000);
		document.addEventListener('visibilitychange', check);
		return () => {
			clearInterval(timer);
			document.removeEventListener('visibilitychange', check);
		};
	});
</script>

<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- 같은 페이지 안의 위치 -->
<a class="skip" href="#main">본문으로 건너뛰기</a>

<header class="top">
	<div class="inner">
		<a href={resolve('/')} class="logo"><img src={logo} alt="" width="28" height="28" />Planet</a>

		<nav class="links" aria-label="주요 메뉴">
			{#if user}<a href={resolve('/')} aria-current={current(resolve('/'))}>홈</a>{/if}
			<a href={resolve('/explore')} aria-current={current(resolve('/explore'))}>탐색</a>
			{#if user}
				<a href={resolve('/orbiters')} aria-current={current(resolve('/orbiters'))}>Orbit 관리</a>
			{/if}
		</nav>

		<form class="search" role="search" onsubmit={handleSearch}>
			<Icon name="search" size={16} />
			<input
				class="input"
				type="search"
				placeholder="사용자 검색"
				aria-label="사용자 검색"
				bind:value={query}
			/>
		</form>

		<div class="right">
			<a class="icon-btn search-link" href={resolve('/search')} aria-label="사용자 검색"
				><Icon name="search" /></a
			>
			{#if user}
				<div class="desktop">
					<NotificationBell />
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()로 만든 경로 -->
					<a class="icon-btn" href={profilePath} aria-label="내 프로필"
						><Avatar name={user.nickname} src={user.profile_image} size={32} /></a
					>
				</div>
			{:else}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()로 만든 경로 -->
				<a href={loginPath(path)} class="btn primary">로그인</a>
			{/if}
		</div>
	</div>
</header>

<main id="main">
	{@render children()}
</main>

{#if !user}<footer><LegalLinks /></footer>{/if}

<Toast />

{#if user}
	<nav class="tabbar" aria-label="하단 메뉴">
		<a href={resolve('/')} aria-current={current(resolve('/'))}><Icon name="home" size={22} />홈</a>
		<a href={resolve('/explore')} aria-current={current(resolve('/explore'))}
			><Icon name="compass" size={22} />탐색</a
		>
		<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()한 경로에 쿼리만 덧붙임 -->
		<a href="{resolve('/')}?new=1" class="add"><span><Icon name="plus" size={22} /></span>추가</a>
		<a href={resolve('/notifications')} aria-current={current(resolve('/notifications'))}>
			<Icon name="bell" size={22} />알림
			{#if unread.count > 0}<span class="badge">{unread.count > 99 ? '99+' : unread.count}</span
				>{/if}
		</a>
		<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()로 만든 경로 -->
		<a href={profilePath} aria-current={current(profilePath)}><Icon name="user" size={22} />나</a>
	</nav>
{/if}

<style>
	footer {
		padding: var(--space-xl) var(--space-md);
	}
	.skip {
		position: absolute;
		top: -60px;
		left: var(--space-md);
		z-index: var(--z-modal);
		padding: var(--space-xs) var(--space-md);
		background: var(--surface);
		border-radius: var(--radius-md);
	}
	.skip:focus {
		top: var(--space-xs);
	}
	.top {
		position: sticky;
		top: 0;
		z-index: var(--z-nav);
		background: var(--surface);
		border-bottom: 1px solid var(--border);
	}
	.inner {
		display: flex;
		align-items: center;
		gap: var(--space-lg);
		max-width: var(--page-wide);
		height: var(--header-height);
		margin: 0 auto;
		padding: 0 var(--space-xl);
	}
	.logo {
		display: flex;
		min-height: var(--tap);
		align-items: center;
		gap: var(--space-xs);
		font-size: 1.125rem;
		font-weight: 700;
		letter-spacing: -0.02em;
	}
	.links {
		display: flex;
		gap: var(--space-2xs);
	}
	.links a {
		padding: var(--space-xs) var(--space-sm);
		border-radius: var(--radius-md);
		color: var(--text-secondary);
		font-weight: 600;
	}
	@media (hover: hover) {
		.links a:hover {
			background: var(--surface-hover);
		}
	}
	.links a[aria-current] {
		background: var(--surface-hover);
		color: var(--text-primary);
	}
	.search {
		position: relative;
		width: 260px;
		margin-left: auto;
		color: var(--text-secondary);
	}
	.search :global(svg) {
		position: absolute;
		top: 12px;
		left: 12px;
	}
	.search .input {
		height: 40px;
		padding-left: 36px;
		background: var(--surface-alt);
		border-color: var(--border);
	}
	.right,
	.desktop {
		display: flex;
		align-items: center;
		gap: var(--space-2xs);
	}
	.search-link,
	.tabbar {
		display: none;
	}
	main {
		padding-bottom: var(--tabbar-height);
	}
	@media (max-width: 800px) {
		.inner {
			gap: var(--space-sm);
		}
		.search {
			width: 180px;
		}
	}
	@media (max-width: 640px) {
		.inner {
			justify-content: space-between;
			padding: 0 var(--space-xs) 0 var(--space-md);
		}
		.links,
		.search,
		.desktop {
			display: none;
		}
		.search-link {
			display: inline-flex;
		}
		.tabbar {
			display: grid;
			position: fixed;
			inset: auto 0 0;
			z-index: var(--z-nav);
			grid-template-columns: repeat(5, 1fr);
			height: var(--tabbar-height);
			padding-bottom: env(safe-area-inset-bottom);
			background: var(--surface);
			border-top: 1px solid var(--border);
		}
		.tabbar a {
			display: flex;
			position: relative;
			flex-direction: column;
			align-items: center;
			justify-content: center;
			gap: 2px;
			color: var(--text-secondary);
			font-size: 0.6875rem;
			font-weight: 600;
		}
		.tabbar a:active {
			opacity: 0.6;
		}
		.tabbar a[aria-current] {
			color: var(--planet-primary-text);
		}
		.add span {
			display: flex;
			padding: 2px 12px;
			background: var(--planet-primary);
			border-radius: 999px;
			color: var(--text-on-primary);
		}
		.tabbar .badge {
			position: absolute;
			top: 6px;
			left: calc(50% + 4px);
		}
	}
</style>
