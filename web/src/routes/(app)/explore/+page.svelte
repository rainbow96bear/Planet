<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import FeedCard from '$lib/components/FeedCard.svelte';
	import type { Feed } from '$lib/types/feed';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	// 반응을 누르면 서버 응답을 기다리지 않고 먼저 바꾸기 위해 덮어쓸 수 있는 $derived를 쓴다.
	let feeds = $derived(data.feeds ?? []);

	function update(id: string, patch: Partial<Feed>) {
		feeds = feeds.map((f) => (f.feed_id === id ? { ...f, ...patch } : f));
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

<div class="page narrow">
	<div class="page-head">
		<h1 class="page-title">탐색</h1>
		{#if data.user}
			<div class="segmented" role="group" aria-label="피드 종류">
				<button aria-pressed={data.tab === 'orbit'} onclick={() => openTab('orbit')}>Orbit</button>
				<button aria-pressed={data.tab === 'all'} onclick={() => openTab('all')}>전체</button>
			</div>
		{/if}
	</div>

	{#if data.feeds === null}
		<div class="empty">
			<strong>활동을 불러오지 못했습니다</strong>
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
	{/if}
</div>

<style>
	ul {
		display: flex;
		flex-direction: column;
		gap: var(--space-sm);
	}
</style>
