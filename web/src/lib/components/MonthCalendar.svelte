<script lang="ts">
	import type { CalendarEvent, OrbitEvent } from '$lib/types/event';
	import { formatDay, isSameDay } from '$lib/utils/date';

	let {
		year,
		month,
		today,
		selected,
		busy,
		eventsOn,
		orbitEventsOn,
		onSelect
	}: {
		year: number;
		month: number;
		today: Date;
		selected: Date;
		busy: boolean;
		eventsOn: (d: Date) => CalendarEvent[];
		orbitEventsOn: (d: Date) => OrbitEvent[];
		onSelect: (d: Date) => void;
	} = $props();

	const MAX_TITLES = 2;
	const WEEKDAYS = ['일', '월', '화', '수', '목', '금', '토'];

	const blanks = $derived(new Date(year, month - 1, 1).getDay());
	const cells = $derived(
		Array.from({ length: new Date(year, month, 0).getDate() }, (_, i) => {
			const d = new Date(year, month - 1, i + 1);
			return { d, mine: eventsOn(d), orbit: orbitEventsOn(d) };
		})
	);
</script>

<div class="weekdays" aria-hidden="true">
	{#each WEEKDAYS as w, i (w)}<span class={{ sun: i === 0, sat: i === 6 }}>{w}</span>{/each}
</div>

<div class={['grid', { busy }]} aria-busy={busy}>
	{#each cells as { d, mine, orbit }, i (d.getTime())}
		<button
			class={['cell', { selected: isSameDay(d, selected), today: isSameDay(d, today) }]}
			style:grid-column-start={i === 0 ? blanks + 1 : undefined}
			onclick={() => onSelect(d)}
			aria-pressed={isSameDay(d, selected)}
			aria-label="{formatDay(d)}, 일정 {mine.length}개{orbit.length
				? `, Orbit 일정 ${orbit.length}개`
				: ''}"
		>
			<span class={['num', { sun: d.getDay() === 0, sat: d.getDay() === 6 }]}>{d.getDate()}</span>
			<span class="titles">
				{#each mine.slice(0, MAX_TITLES) as event (event.id)}
					<span class={['title', { done: event.is_completed }]}>{event.title}</span>
				{/each}
				{#if mine.length > MAX_TITLES}<span class="more">+{mine.length - MAX_TITLES}</span>{/if}
			</span>
			<span class="dots">
				{#each mine.slice(0, 3) as event (event.id)}<i class="mine"></i>{/each}
				{#if orbit.length > 0}<i class="orbit"></i>{/if}
			</span>
		</button>
	{/each}
</div>

<style>
	.weekdays,
	.grid {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
	}
	.weekdays {
		padding: var(--space-2xs) 0 var(--space-xs);
		color: var(--text-secondary);
		font-size: 0.75rem;
		font-weight: 600;
		text-align: center;
	}
	.sun {
		color: var(--danger-text);
	}
	.sat {
		color: var(--planet-primary-text);
	}
	.grid {
		gap: 4px;
		transition: opacity var(--transition-fast);
	}
	.grid.busy {
		opacity: 0.45;
	}
	.cell {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		min-height: 92px;
		padding: 6px;
		overflow: hidden;
		background: var(--surface);
		border: 1px solid var(--border-subtle);
		border-radius: var(--radius-md);
		text-align: left;
	}
	.cell:hover {
		border-color: var(--border-strong);
	}
	.cell.selected {
		background: rgba(var(--planet-primary-rgb), 0.1);
		border-color: var(--planet-primary);
	}
	.num {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		align-self: flex-start;
		min-width: 24px;
		height: 24px;
		font-size: 0.8125rem;
		font-variant-numeric: tabular-nums;
	}
	.today .num {
		background: var(--planet-primary);
		border-radius: 50%;
		color: var(--text-on-primary);
		font-weight: 700;
	}
	.titles {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin-top: 2px;
	}
	.title {
		overflow: hidden;
		padding: 1px 5px;
		background: rgba(var(--planet-primary-rgb), 0.16);
		border-radius: 4px;
		font-size: 0.75rem;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.title.done {
		color: var(--text-secondary);
		text-decoration: line-through;
	}
	.more {
		padding-left: 5px;
		color: var(--text-secondary);
		font-size: 0.6875rem;
	}
	.dots {
		display: flex;
		gap: 3px;
		height: 6px;
		margin-top: auto;
	}
	.dots i {
		width: 6px;
		height: 6px;
		border-radius: 50%;
	}
	.dots .mine {
		display: none;
		background: var(--planet-primary);
	}
	.dots .orbit {
		background: var(--text-secondary);
	}
	/* 좁은 칸에서는 제목을 읽을 수 없으므로 점으로 바꾸고, 제목은 아래 목록에서 보여준다. */
	@media (max-width: 640px) {
		.grid {
			gap: 2px;
		}
		.cell {
			align-items: center;
			min-height: 48px;
			padding: 4px 0 6px;
			background: transparent;
			border-color: transparent;
		}
		.num {
			align-self: center;
			min-width: 28px;
			height: 28px;
			font-size: 0.9375rem;
		}
		.titles {
			display: none;
		}
		.dots {
			margin-top: 3px;
		}
		.dots .mine {
			display: block;
		}
	}
</style>
