<script lang="ts">
	import { resolve } from '$app/paths';
	import type { OrbitEvent } from '$lib/types/event';
	import { dedupeParticipants } from '$lib/utils/orbit';
	import { formatTimeRange } from '$lib/utils/schedule';
	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';
	import Modal from './Modal.svelte';

	let {
		events,
		rangeStartMin,
		rangeEndMin,
		densityBuckets,
		bucketMinutes,
		onClose
	}: {
		// 선택한 시간과 겹치는 Orbit 일정
		events: OrbitEvent[];
		rangeStartMin: number;
		rangeEndMin: number;
		densityBuckets: number[];
		bucketMinutes: number;
		onClose: () => void;
	} = $props();

	const HOURS = [0, 6, 12, 18, 24];

	const clock = (min: number) =>
		`${String(Math.floor(min / 60)).padStart(2, '0')}:${String(min % 60).padStart(2, '0')}`;

	const people = $derived(dedupeParticipants(events).length);
	const max = $derived(Math.max(...densityBuckets, 1));
	const isActive = (i: number) =>
		i * bucketMinutes < rangeEndMin && (i + 1) * bucketMinutes > rangeStartMin;
</script>

<Modal title="{clock(rangeStartMin)}–{clock(rangeEndMin)}" {onClose}>
	<p class="hint">이 시간에 {people}명의 일정 {events.length}개가 있습니다.</p>

	<ul class="list">
		{#each events as event (event.id)}
			<li>
				<a class="event" href={resolve('/(app)/events/[id]', { id: event.id })}>
					<Avatar name={event.nickname} src={event.profile_image} size={36} />
					<span class="person-text">
						<span>{event.title}</span>
						<span>{formatTimeRange(event.start_at, event.end_at)} · {event.nickname}</span>
					</span>
					<Icon name="right" size={18} />
				</a>
			</li>
		{/each}
	</ul>

	<h3 class="section-title">시간대별 Orbit 일정</h3>
	<div class="chart" role="img" aria-label="하루 동안 시간대별 Orbit 일정 수">
		{#each densityBuckets as count, i (i)}
			<span class={{ active: isActive(i) }} style:height="{Math.max((count / max) * 100, 4)}%"
			></span>
		{/each}
	</div>
	<div class="hours" aria-hidden="true">
		{#each HOURS as h (h)}<span>{h}시</span>{/each}
	</div>
</Modal>

<style>
	ul {
		margin: var(--space-sm) 0 var(--space-lg);
	}
	.event {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		padding: var(--space-xs) var(--space-sm);
	}
	@media (hover: hover) {
		.event:hover {
			background: var(--surface-hover);
		}
	}
	.event .person-text {
		flex: 1;
	}
	.chart {
		display: flex;
		align-items: flex-end;
		gap: 2px;
		height: 56px;
		margin-top: var(--space-xs);
	}
	.chart span {
		flex: 1;
		background: var(--border);
		border-radius: 2px;
	}
	.chart .active {
		background: var(--planet-primary);
	}
	.hours {
		display: flex;
		justify-content: space-between;
		margin-top: 4px;
		color: var(--text-secondary);
		font-size: 0.75rem;
	}
</style>
