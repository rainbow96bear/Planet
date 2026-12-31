<script lang="ts">
	import { tick } from 'svelte';
	import { fitItems, toDots, type DayItem } from '$lib/utils/calendar';
	import { formatDay, isSameDay, shiftDate, WEEKDAYS } from '$lib/utils/date';

	let {
		year,
		month,
		today,
		selected,
		busy,
		itemsOn,
		onSelect,
		onAdd
	}: {
		year: number;
		month: number;
		today: Date;
		selected: Date;
		busy: boolean;
		itemsOn: (d: Date) => DayItem[];
		onSelect: (d: Date) => void;
		// 내 달력이면 칸을 두 번 눌러 일정을 추가한다.
		onAdd?: () => void;
	} = $props();

	const MAX_ROWS = 4;
	const ARROWS: Record<string, number> = {
		ArrowLeft: -1,
		ArrowRight: 1,
		ArrowUp: -7,
		ArrowDown: 7
	};

	const blanks = $derived(new Date(year, month - 1, 1).getDay());
	const cells = $derived(
		Array.from({ length: new Date(year, month, 0).getDate() }, (_, i) => {
			const d = new Date(year, month - 1, i + 1);
			const items = itemsOn(d);
			return { d, count: items.length, dots: toDots(items, 3), ...fitItems(items, MAX_ROWS) };
		})
	);
	const weeks = $derived(Math.ceil((blanks + cells.length) / 7));

	let grid: HTMLDivElement;

	// 방향키로 날짜를 옮긴다. 달의 끝을 넘으면 옆 달로 이어진다.
	async function handleKey(e: KeyboardEvent) {
		const step = ARROWS[e.key];
		if (!step || e.altKey || e.ctrlKey || e.metaKey) return;
		e.preventDefault();
		onSelect(shiftDate(selected, step));
		await tick();
		grid.querySelector<HTMLElement>('[aria-pressed="true"]')?.focus();
	}
</script>

<div class="weekdays" aria-hidden="true">
	{#each WEEKDAYS as w, i (w)}<span class={{ sun: i === 0, sat: i === 6 }}>{w}</span>{/each}
</div>

<div bind:this={grid} class={['grid', { busy }]} style:--weeks={weeks} aria-busy={busy}>
	{#if blanks}<span class="blank" style:grid-column="1 / {blanks + 1}"></span>{/if}
	{#each cells as { d, count, dots, shown, hidden }, i (d.getTime())}
		<button
			class={['cell', { selected: isSameDay(d, selected), today: isSameDay(d, today) }]}
			onclick={() => onSelect(d)}
			ondblclick={onAdd}
			onkeydown={handleKey}
			tabindex={isSameDay(d, selected) || (i === 0 && selected.getMonth() !== month - 1) ? 0 : -1}
			aria-pressed={isSameDay(d, selected)}
			aria-label="{formatDay(d)}, 일정 {count}개"
		>
			<span class={['num', { sun: d.getDay() === 0, sat: d.getDay() === 6 }]}>{d.getDate()}</span>
			<span class="items">
				{#each shown as item (item.id)}
					<span class={['item', `tone-${item.tone}`, { done: item.done }]} title={item.detail}
						>{item.title}</span
					>
				{/each}
				{#if hidden.length > 0}
					<span class="more" title={hidden.map((item) => item.detail).join('\n')}
						>+{hidden.length}
						{#each toDots(hidden, 4) as tone (tone)}<i class="tone-{tone}"></i>{/each}
					</span>
				{/if}
			</span>
			<span class="dots">
				{#each dots as tone (tone)}<i class="tone-{tone}"></i>{/each}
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
		padding-bottom: var(--space-xs);
		color: var(--text-secondary);
		font-size: 0.75rem;
		font-weight: 600;
		text-indent: 12px;
	}
	.sun {
		color: var(--sunday);
	}
	.sat {
		color: var(--saturday);
	}
	/* 화면 높이에 맞춰 칸을 늘려 한 달이 스크롤 없이 보이게 한다. */
	.grid {
		grid-auto-rows: minmax(
			clamp(96px, calc((100dvh - var(--header-height) - 190px) / var(--weeks)), 148px),
			auto
		);
		transition: opacity var(--transition-fast);
	}
	.grid.busy {
		opacity: 0.45;
	}
	/* 칸마다 테두리를 두르는 대신 줄마다 선 하나만 긋는다. */
	.cell {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 6px;
		overflow: hidden;
		background: transparent;
		border: none;
		border-top: 1px solid var(--border-subtle);
		text-align: left;
	}
	.blank {
		border-top: 1px solid var(--border-subtle);
	}
	@media (hover: hover) {
		.cell:hover {
			background: var(--surface-alt);
		}
	}
	.cell.selected {
		background: rgba(var(--planet-primary-rgb), 0.1);
		box-shadow: inset 0 0 0 1.5px var(--planet-primary);
		border-top-color: transparent;
		border-radius: var(--radius-sm);
	}
	.cell:focus-visible {
		outline-offset: -2px;
	}
	.num {
		display: inline-flex;
		flex-shrink: 0;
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
	.items {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.item {
		overflow: hidden;
		padding: 1px 6px;
		background: var(--tone-bg);
		border-left: 3px solid var(--tone-dot);
		border-radius: 4px;
		color: var(--tone-text);
		font-size: 0.75rem;
		font-weight: 500;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.item.done {
		text-decoration: line-through;
		opacity: 0.65;
	}
	.more {
		display: flex;
		align-items: center;
		gap: 4px;
		padding-left: 9px;
		color: var(--text-secondary);
		font-size: 0.6875rem;
		font-weight: 600;
	}
	.dots {
		display: none;
		gap: 3px;
		height: 6px;
	}
	.more i,
	.dots i {
		width: 6px;
		height: 6px;
		background: var(--tone-dot);
		border-radius: 50%;
	}
	/* 목록이 달력 아래로 내려가는 폭에서는 목록이 너무 밀리지 않게 한다. */
	@media (max-width: 900px) {
		.grid {
			grid-auto-rows: minmax(100px, auto);
		}
	}
	/* 좁은 칸에서는 제목을 읽을 수 없으므로 점으로 바꾸고, 제목은 아래 목록에서 보여준다. */
	@media (max-width: 640px) {
		.weekdays {
			text-align: center;
			text-indent: 0;
		}
		.blank {
			border: none;
		}
		.grid {
			grid-auto-rows: auto;
			gap: 2px;
		}
		.cell {
			align-items: center;
			min-height: 48px;
			padding: 4px 0 6px;
			border: none;
		}
		.cell.selected {
			border-radius: var(--radius-md);
			box-shadow: none;
		}
		.num {
			align-self: center;
			min-width: 28px;
			height: 28px;
			font-size: 0.9375rem;
		}
		.items {
			display: none;
		}
		.dots {
			display: flex;
		}
	}
</style>
