<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import Calendar from '$lib/components/Calendar.svelte';
	import Landing from '$lib/components/Landing.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let calendar = $state<Calendar>();

	// 하단 메뉴의 "추가"는 /?new=1로 온다. 새로고침해도 다시 열리지 않도록 주소에서 지운다.
	$effect(() => {
		if (calendar && page.url.searchParams.has('new')) {
			calendar.openNew();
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
