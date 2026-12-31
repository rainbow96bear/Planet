<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { MediaQuery } from 'svelte/reactivity';
	import { getOlderFeeds } from '$lib/api/feed';
	import { mayHaveMore } from '$lib/api/page';
	import ErrorNumber from '$lib/components/ErrorNumber.svelte';
	import FeedCard from '$lib/components/FeedCard.svelte';
	import MoreButton from '$lib/components/MoreButton.svelte';
	import PageHead from '$lib/components/PageHead.svelte';
	import UpcomingOrbit from '$lib/components/UpcomingOrbit.svelte';
	import type { Feed } from '$lib/types/feed';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	// 옆단은 넓은 화면에만 있다. 휴대폰에서는 불러오지도 않는다.
	const wideQuery = new MediaQuery('min-width: 1000px');
	const wide = $derived(wideQuery.current);

	// 반응을 누르면 서버 응답을 기다리지 않고 먼저 바꾸기 위해 덮어쓸 수 있는 $derived를 쓴다.
	let feeds = $derived(data.feeds ?? []);
	let hasMore = $derived(mayHaveMore(data.feeds ?? []));

	function update(id: string, patch: Partial<Feed>) {
		feeds = feeds.map((f) => (f.feed_id === id ? { ...f, ...patch } : f));
	}

	async function loadMore() {
		const current = data;
		const older = await getOlderFeeds(data.tab, feeds[feeds.length - 1]);
		if (current !== data) return; // 기다리는 사이 탭을 바꿨다
		feeds = [...feeds, ...older];
		hasMore = mayHaveMore(older);
	}

	function openTab(tab: PageData['tab']) {
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()한 경로에 쿼리만 덧붙임
		goto(resolve('/explore') + (tab === 'all' ? '?tab=all' : ''), {
			replaceState: true,
			keepFocus: true
		});
	}
</script>

<svelte:head><title>탐색 · Planet</title></svelte:head>

<div class="page medium explore">
	<div class="feed">
		<PageHead title="탐색">
			{#if data.user}
				<div class="segmented" role="group" aria-label="피드 종류">
					<button aria-pressed={data.tab === 'orbit'} onclick={() => openTab('orbit')}>Orbit</button
					>
					<button aria-pressed={data.tab === 'all'} onclick={() => openTab('all')}>전체</button>
				</div>
			{/if}
		</PageHead>

		{#if data.feeds === null}
			<div class="empty">
				<strong>활동을 불러오지 못했습니다</strong>
				<ErrorNumber of={data.ref} />
				<button class="btn" onclick={() => invalidateAll()}>다시 시도</button>
			</div>
		{:else if feeds.length === 0}
			<div class="empty">
				{#if data.tab === 'orbit'}
					<strong>아직 볼 수 있는 활동이 없습니다</strong>
					<span>관심 있는 사람을 Orbit하면 공개한 일정이 여기에 표시됩니다.</span>
					<a class="btn primary" href={resolve('/search')}>사용자 찾기</a>
				{:else}
					<strong>전체 공개된 일정이 아직 없습니다</strong>
				{/if}
			</div>
		{:else}
			<ul>
				{#each feeds as feed (feed.feed_id)}
					<li><FeedCard {feed} onupdate={(patch) => update(feed.feed_id, patch)} /></li>
				{/each}
			</ul>
			{#if hasMore}<MoreButton onLoad={loadMore} />{/if}
		{/if}
	</div>

	{#if wide}
		<aside>
			{#if data.user}
				<UpcomingOrbit />
			{:else}
				<section class="card">
					<h2 class="section-title">Planet은 처음인가요?</h2>
					<p class="hint">
						로그인하면 관심 있는 사람의 일정을 내 달력에 겹쳐 보고, 내 일정은 보여주고 싶은
						사람에게만 공유할 수 있습니다.
					</p>
					<a class="btn primary block" href={resolve('/login')}>로그인</a>
				</section>
			{/if}
		</aside>
	{/if}
</div>

<style>
	.explore {
		display: grid;
		grid-template-columns: minmax(0, var(--page-narrow)) var(--aside);
		align-items: start;
		justify-content: center;
		gap: var(--space-2xl);
	}
	aside {
		position: sticky;
		top: calc(var(--header-height) + var(--space-xl));
	}
	aside .card {
		display: flex;
		flex-direction: column;
		gap: var(--space-sm);
	}
	@media (max-width: 999px) {
		.explore {
			grid-template-columns: minmax(0, var(--page-narrow));
		}
	}
	ul {
		display: flex;
		flex-direction: column;
		gap: var(--space-sm);
	}
</style>
