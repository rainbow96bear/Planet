<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import Calendar from '$lib/components/Calendar.svelte';
	import InstallCard from '$lib/components/InstallCard.svelte';
	import Landing from '$lib/components/Landing.svelte';
	import { install } from '$lib/state/install.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let calendar = $state<Calendar>();

	// 하단 메뉴의 "추가"는 /?new=1, 일정 알림은 /?date=2026-12-30으로 온다.
	// 새로고침해도 다시 적용되지 않도록 주소에서 지운다.
	$effect(() => {
		if (!calendar) return;
		const { searchParams } = page.url;
		const [, year, month, day] = searchParams.get('date')?.match(/^(\d{4})-(\d\d)-(\d\d)$/) ?? [];
		if (year) calendar.select(new Date(Number(year), Number(month) - 1, Number(day)));
		if (searchParams.has('new')) calendar.openNew();
		if (searchParams.has('new') || searchParams.has('date')) {
			goto(resolve('/'), { replaceState: true, noScroll: true, keepFocus: true });
		}
	});
</script>

<svelte:head>
	<title>{data.user ? '홈 · Planet' : 'Planet · 친구의 시간과 내 시간을 한곳에서'}</title>
	<meta
		name="description"
		content="일정을 기록하고, 보여주고 싶은 사람에게만 공유하는 캘린더 Planet"
	/>
</svelte:head>

{#if data.user && data.calendar}
	<div class="page">
		<h1 class="sr-only">내 캘린더</h1>
		{#if install.suggested}
			<div class="install"><InstallCard onClose={() => install.dismiss()} /></div>
		{/if}
		<Calendar
			bind:this={calendar}
			userid={data.user.id}
			isOwner
			title="내 일정"
			initial={data.calendar}
		/>
	</div>
{:else}
	<Landing />
{/if}

<style>
	.install {
		margin-bottom: var(--space-md);
	}
	@media (max-width: 640px) {
		/* 달력이 위쪽 여백만큼 올라오므로 그만큼 더 띄운다. */
		.install {
			margin-bottom: calc(var(--space-md) + var(--space-sm));
		}
	}
</style>
