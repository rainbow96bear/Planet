<script lang="ts">
	import { untrack } from 'svelte';
	import {
		deleteEvent,
		getEventsByMonth,
		getOrbitEventsByMonth,
		setEventCompletion
	} from '$lib/api/event';
	import type { CalendarEvent, EventScope, OrbitEvent, OrbitLaneItem } from '$lib/types/event';
	import { install } from '$lib/state/install.svelte';
	import { isSameDay, shiftDate } from '$lib/utils/date';
	import { onResume } from '$lib/utils/resume';
	import { DAY_MINUTES, endMinutesClamped, startMinutes } from '$lib/utils/schedule';
	import DayPanel from './DayPanel.svelte';
	import EventModal from './EventModal.svelte';
	import Icon from './Icon.svelte';
	import MonthCalendar from './MonthCalendar.svelte';
	import OrbitDetailModal from './OrbitDetailModal.svelte';
	import WeekStrip from './WeekStrip.svelte';

	let {
		userid,
		isOwner,
		title,
		initial
	}: {
		userid: string;
		isOwner: boolean;
		// 하루 목록의 제목. 예: 내 일정, 민수님의 일정
		title: string;
		// 서버에서 미리 불러온 달. events가 null이면 불러오지 못한 것이다.
		initial: {
			year: number;
			month: number;
			events: CalendarEvent[] | null;
			orbitEvents: OrbitEvent[] | null;
		};
	} = $props();

	const BUCKET_MINUTES = 30;

	const first = untrack(() => initial);
	let year = $state(first.year);
	let month = $state(first.month);
	let events = $state<CalendarEvent[]>(first.events ?? []);
	let orbitEvents = $state<OrbitEvent[]>(first.orbitEvents ?? []);
	let today = $state(new Date());
	let selected = $state(untrack(() => today));

	let busy = $state(false);
	let loadFailed = $state(first.events === null || first.orbitEvents === null);
	let actionError = $state('');

	// 휴대폰에서만 쓰는 보기 전환. PC는 항상 월간 달력을 보여준다.
	let mobileView = $state<'week' | 'month'>('week');
	let showMine = $state(true);
	let showOrbit = $state(true);

	let modal = $state<{ event?: CalendarEvent } | null>(null);
	let openedOrbit = $state<OrbitLaneItem | null>(null);

	// 빠르게 달을 넘길 때 늦게 도착한 이전 달의 응답을 버리기 위한 번호
	let requestId = 0;

	export async function reload() {
		const id = ++requestId;
		busy = true;
		loadFailed = false;
		try {
			const [mine, orbit] = await Promise.all([
				getEventsByMonth(userid, year, month),
				isOwner ? getOrbitEventsByMonth(year, month) : Promise.resolve([])
			]);
			if (id !== requestId) return;
			events = mine;
			orbitEvents = orbit;
		} catch {
			if (id === requestId) loadFailed = true;
		} finally {
			if (id === requestId) busy = false;
		}
	}

	// 날짜가 바뀐 뒤 돌아왔을 때 어제를 보고 있었다면 오늘로 옮긴다.
	$effect(() =>
		onResume(() => {
			const now = new Date();
			const follow = isSameDay(selected, today) && !isSameDay(today, now) && !modal && !openedOrbit;
			today = now;
			if (follow) {
				selected = now;
				year = now.getFullYear();
				month = now.getMonth() + 1;
			}
			reload();
		})
	);

	export function openNew() {
		modal = {};
	}

	export async function select(date: Date) {
		selected = date;
		actionError = '';
		if (date.getFullYear() === year && date.getMonth() + 1 === month) return;
		year = date.getFullYear();
		month = date.getMonth() + 1;
		events = [];
		orbitEvents = [];
		await reload();
	}

	function moveMonth(offset: number) {
		const target = new Date(year, month - 1 + offset, 1);
		const now = new Date();
		const isThisMonth =
			target.getFullYear() === now.getFullYear() && target.getMonth() === now.getMonth();
		select(isThisMonth ? now : target);
	}

	const onDay = <T extends { start_at: string }>(list: T[], d: Date) =>
		list
			.filter((e) => isSameDay(new Date(e.start_at), d))
			.sort((a, b) => a.start_at.localeCompare(b.start_at));

	const eventsOn = (d: Date) => (showMine ? onDay(events, d) : []);
	const orbitEventsOn = (d: Date) => (isOwner && showOrbit ? onDay(orbitEvents, d) : []);

	async function handleToggle(event: CalendarEvent) {
		const next = !event.is_completed;
		const apply = (value: boolean) => {
			events = events.map((e) => (e.id === event.id ? { ...e, is_completed: value } : e));
		};
		actionError = '';
		apply(next);
		try {
			await setEventCompletion(event.id, next);
		} catch {
			apply(!next);
			actionError = '완료 상태를 바꾸지 못했습니다. 다시 시도해 주세요.';
		}
	}

	async function handleSaved(event: CalendarEvent, many: boolean) {
		if (!modal?.event) install.markReady();
		modal = null;
		events = [...events.filter((e) => e.id !== event.id), event];
		await select(new Date(event.start_at));
		if (many) await reload();
	}

	async function handleDelete(event: CalendarEvent, scope: EventScope) {
		await deleteEvent(event.id, scope);
		events = events.filter((e) => e.id !== event.id);
		modal = null;
		if (scope === 'following') await reload();
	}

	function minuteRange(e: OrbitEvent) {
		const startMin = startMinutes(e.start_at);
		return { startMin, endMin: Math.max(endMinutesClamped(e.start_at, e.end_at), startMin + 1) };
	}

	const orbitDetail = $derived.by(() => {
		if (!openedOrbit) return null;
		const { startMin, endMin } = openedOrbit;
		const list = onDay(orbitEvents, selected).map((event) => ({ event, ...minuteRange(event) }));
		return {
			overlapping: list
				.filter((e) => e.startMin < endMin && e.endMin > startMin)
				.map((e) => e.event),
			// 30분 칸마다 겹치는 일정 수
			density: Array.from({ length: DAY_MINUTES / BUCKET_MINUTES }, (_, i) => {
				const from = i * BUCKET_MINUTES;
				return list.filter((e) => e.startMin < from + BUCKET_MINUTES && e.endMin > from).length;
			})
		};
	});
</script>

<div class="calendar">
	<section class={['board', { week: mobileView === 'week' }]}>
		<header>
			<div class="nav">
				<button class="icon-btn" aria-label="이전 달" onclick={() => moveMonth(-1)}
					><Icon name="left" /></button
				>
				<h2>{year}년 {month}월</h2>
				<button class="icon-btn" aria-label="다음 달" onclick={() => moveMonth(1)}
					><Icon name="right" /></button
				>
			</div>
			<div class="tools">
				{#if !isSameDay(selected, today)}
					<button class="btn" onclick={() => select(new Date())}>오늘</button>
				{/if}
				<div class="segmented view-switch" role="group" aria-label="달력 보기">
					<button aria-pressed={mobileView === 'week'} onclick={() => (mobileView = 'week')}
						>주</button
					>
					<button aria-pressed={mobileView === 'month'} onclick={() => (mobileView = 'month')}
						>월</button
					>
				</div>
			</div>
		</header>

		{#if isOwner}
			<div class="layers" role="group" aria-label="표시할 일정">
				<button aria-pressed={showMine} onclick={() => (showMine = !showMine)}
					><i class="mine"></i>내 일정</button
				>
				<button aria-pressed={showOrbit} onclick={() => (showOrbit = !showOrbit)}
					><i class="orbit"></i>Orbit 일정</button
				>
			</div>
		{/if}

		<div class="month-view">
			<MonthCalendar
				{year}
				{month}
				{today}
				{selected}
				{busy}
				{eventsOn}
				{orbitEventsOn}
				onSelect={select}
			/>
		</div>
		<div class="week-view">
			<button class="icon-btn" aria-label="이전 주" onclick={() => select(shiftDate(selected, -7))}
				><Icon name="left" size={18} /></button
			>
			<WeekStrip {today} {selected} {eventsOn} {orbitEventsOn} onSelect={select} />
			<button class="icon-btn" aria-label="다음 주" onclick={() => select(shiftDate(selected, 7))}
				><Icon name="right" size={18} /></button
			>
		</div>
	</section>

	<div class="day">
		{#if loadFailed}
			<div class="alert" role="alert">
				일정을 불러오지 못했습니다.
				<button class="btn" onclick={reload}>다시 시도</button>
			</div>
		{/if}
		{#if actionError}<p class="alert" role="alert">{actionError}</p>{/if}
		<DayPanel
			date={selected}
			{title}
			{isOwner}
			events={showMine ? eventsOn(selected) : null}
			orbitEvents={isOwner && showOrbit ? orbitEventsOn(selected) : null}
			onAdd={openNew}
			onEdit={(event) => (modal = { event })}
			onToggle={handleToggle}
			onOpenOrbit={(event) => (openedOrbit = { event, ...minuteRange(event) })}
		/>
	</div>
</div>

{#if modal}
	<EventModal
		date={selected}
		event={modal.event}
		onClose={() => (modal = null)}
		onSaved={handleSaved}
		onDelete={handleDelete}
	/>
{/if}

{#if openedOrbit && orbitDetail}
	<OrbitDetailModal
		events={orbitDetail.overlapping}
		rangeStartMin={openedOrbit.startMin}
		rangeEndMin={openedOrbit.endMin}
		densityBuckets={orbitDetail.density}
		bucketMinutes={BUCKET_MINUTES}
		onClose={() => (openedOrbit = null)}
	/>
{/if}

<style>
	.calendar {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 340px;
		align-items: start;
		gap: var(--space-xl);
	}
	.board {
		padding: var(--space-md);
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
	}
	header,
	.nav,
	.tools,
	.layers {
		display: flex;
		align-items: center;
	}
	header {
		justify-content: space-between;
		gap: var(--space-xs);
	}
	.nav h2 {
		min-width: 104px;
		font-size: 1.0625rem;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
		text-align: center;
	}
	.tools {
		gap: var(--space-xs);
	}
	.layers {
		gap: var(--space-xs);
		margin: var(--space-xs) 0;
	}
	.layers button {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 32px;
		padding: 0 var(--space-sm);
		background: transparent;
		border: 1px solid var(--border);
		border-radius: 999px;
		color: var(--text-secondary);
		font-size: 0.8125rem;
		font-weight: 600;
	}
	.layers button[aria-pressed='true'] {
		background: var(--surface-hover);
		border-color: var(--border-strong);
		color: var(--text-primary);
	}
	.layers button[aria-pressed='false'] i {
		opacity: 0.3;
	}
	.layers i {
		width: 8px;
		height: 8px;
		border-radius: 50%;
	}
	.mine {
		background: var(--planet-primary);
	}
	.orbit {
		background: var(--text-secondary);
	}
	.view-switch,
	.week-view {
		display: none;
	}
	.day {
		display: flex;
		position: sticky;
		top: calc(var(--header-height) + var(--space-md));
		flex-direction: column;
		gap: var(--space-sm);
		min-width: 0;
	}
	@media (max-width: 900px) {
		.calendar {
			grid-template-columns: minmax(0, 1fr);
			gap: var(--space-lg);
		}
		.day {
			position: static;
		}
	}
	@media (max-width: 360px) {
		.nav h2 {
			min-width: 88px;
			font-size: 0.9375rem;
		}
		.tools {
			gap: 2px;
		}
		.tools .btn,
		.view-switch button {
			padding: 0 10px;
		}
		.nav .icon-btn {
			width: 36px;
		}
	}
	/* 휴대폰에서는 카드 테두리를 없애 달력이 화면 너비를 모두 쓰게 한다. */
	@media (max-width: 640px) {
		.calendar {
			gap: var(--space-md);
		}
		.board {
			margin: calc(var(--space-md) * -1) calc(var(--space-md) * -1) 0;
			padding: var(--space-xs) var(--space-xs) var(--space-sm);
			border-width: 0 0 1px;
			border-radius: 0;
		}
		.layers {
			margin: 0 var(--space-xs) var(--space-xs);
		}
		.layers button {
			min-height: 40px;
		}
		.view-switch {
			display: inline-flex;
		}
		.board.week .month-view {
			display: none;
		}
		.board.week .week-view {
			display: grid;
			grid-template-columns: 32px minmax(0, 1fr) 32px;
			align-items: center;
		}
		.week-view .icon-btn {
			width: 32px;
			height: 64px;
		}
	}
</style>
