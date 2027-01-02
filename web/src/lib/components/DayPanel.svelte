<script lang="ts">
	import { resolve } from '$app/paths';
	import type { CalendarEvent, OrbitEvent } from '$lib/types/event';
	import { formatDay, isSameDay } from '$lib/utils/date';
	import { formatTimeRange } from '$lib/utils/schedule';
	import { visibilityIcon, visibilityLabel } from '$lib/utils/visibility';
	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';

	let {
		date,
		title,
		events,
		orbitEvents,
		isOwner,
		onAdd,
		onEdit,
		onToggle,
		onOpenOrbit
	}: {
		date: Date;
		title: string;
		// null이면 그 레이어를 끈 상태
		events: CalendarEvent[] | null;
		orbitEvents: OrbitEvent[] | null;
		isOwner: boolean;
		onAdd: () => void;
		onEdit: (event: CalendarEvent) => void;
		onToggle: (event: CalendarEvent) => void;
		onOpenOrbit: (event: OrbitEvent) => void;
	} = $props();
</script>

{#snippet eventText(event: CalendarEvent)}
	<span class="name">{event.title}</span>
	<span class="hint">
		{#if event.canceled}<b class="canceled">취소됨</b> ·{/if}
		{formatTimeRange(event.start_at, event.end_at)}{event.place ? ` · ${event.place}` : ''}
		{#if isOwner}
			· <Icon name={event.hidden ? 'block' : visibilityIcon(event.visibility)} size={12} />
			{event.hidden ? '운영자가 숨김' : visibilityLabel(event.visibility)}{event.series_id
				? ' · 반복'
				: ''}
		{/if}
	</span>
{/snippet}

<section class="panel" aria-live="polite">
	<header>
		<h2>{formatDay(date)}{isSameDay(date, new Date()) ? ' · 오늘' : ''}</h2>
		{#if isOwner}
			<button class="btn primary add" onclick={onAdd} title="일정 추가 (N)"
				><Icon name="plus" size={16} />일정 추가</button
			>
		{/if}
	</header>

	{#if events}
		<div class="group">
			<h3 class="section-title">{title} <span class="count">{events.length}</span></h3>
			{#if events.length === 0}
				<p class="none">
					{isOwner ? '아직 비어 있는 날입니다.' : '볼 수 있는 일정이 없습니다.'}
				</p>
			{:else}
				<ul class="list">
					{#each events as event (event.id)}
						<li class={['row', { done: event.is_completed, off: event.canceled }]}>
							{#if isOwner}
								<button
									class="check"
									role="checkbox"
									aria-checked={event.is_completed}
									aria-label="{event.title} 완료"
									onclick={() => onToggle(event)}
								>
									<span
										>{#if event.is_completed}<Icon name="check" size={14} />{/if}</span
									>
								</button>
								<button class="main" onclick={() => onEdit(event)} aria-label="{event.title} 수정">
									{@render eventText(event)}
								</button>
							{:else}
								<a class="main other" href={resolve('/(app)/events/[id]', { id: event.id })}>
									{@render eventText(event)}
								</a>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}

	{#if orbitEvents}
		<div class="group">
			<h3 class="section-title">Orbit 일정 <span class="count">{orbitEvents.length}</span></h3>
			{#if orbitEvents.length === 0}
				<p class="none">
					이날 공유된 일정이 없습니다. <a href={resolve('/search')}>사람 찾아보기</a>
				</p>
			{:else}
				<ul class="list">
					{#each orbitEvents as event (event.id)}
						<li class="row">
							<button class="main orbit" onclick={() => onOpenOrbit(event)}>
								<Avatar name={event.nickname} src={event.profile_image} size={32} />
								<span class="text">
									<span class="name">{event.title}</span>
									<span class="hint"
										>{formatTimeRange(event.start_at, event.end_at)}{event.place
											? ` · ${event.place}`
											: ''} · {event.nickname}</span
									>
								</span>
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}
</section>

<style>
	.panel {
		display: flex;
		flex-direction: column;
		gap: var(--space-lg);
		min-width: 0;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-sm);
		min-height: 40px;
	}
	h2 {
		font-size: 1.0625rem;
		font-weight: 700;
	}
	.group {
		display: flex;
		flex-direction: column;
		gap: var(--space-xs);
	}
	.none {
		padding: var(--space-sm) 0;
		color: var(--text-secondary);
		font-size: 0.875rem;
	}
	.none a {
		color: var(--planet-primary-text);
		font-weight: 600;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.hint :global(svg) {
		display: inline;
		vertical-align: -1px;
	}
	.row {
		display: flex;
		align-items: stretch;
	}
	.check {
		display: flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		width: 48px;
		padding: 0;
		background: none;
		border: none;
	}
	.check span {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 22px;
		height: 22px;
		border: 2px solid var(--border-input);
		border-radius: 50%;
	}
	.done .check span {
		background: var(--planet-primary-strong);
		border-color: var(--planet-primary-strong);
		color: var(--surface);
	}
	.main {
		display: flex;
		flex: 1;
		flex-direction: column;
		justify-content: center;
		min-width: 0;
		min-height: 56px;
		padding: var(--space-xs) var(--space-md) var(--space-xs) 0;
		background: none;
		border: none;
		text-align: left;
	}
	.main.other {
		padding-left: var(--space-md);
	}
	.main.orbit {
		flex-direction: row;
		align-items: center;
		justify-content: flex-start;
		gap: var(--space-sm);
		padding-left: var(--space-sm);
	}
	@media (hover: hover) {
		.main:hover {
			background: var(--surface-hover);
		}
	}
	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}
	.name {
		max-width: 100%;
		overflow-wrap: anywhere;
		font-weight: 600;
		line-height: 1.4;
	}
	.canceled {
		color: var(--danger-text);
	}
	.off .name,
	.done .name {
		color: var(--text-secondary);
		text-decoration: line-through;
	}
	/* 휴대폰에는 하단에 추가 버튼이 항상 있으므로 여기서는 덜 강조한다. */
	@media (max-width: 640px) {
		.add {
			background: var(--surface);
			border-color: var(--border);
			color: var(--text-primary);
		}
	}
</style>
