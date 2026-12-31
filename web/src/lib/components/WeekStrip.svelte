<script lang="ts">
	import { toDots, type DayItem } from '$lib/utils/calendar';
	import { formatDay, getWeekDates, isSameDay, WEEKDAYS } from '$lib/utils/date';

	let {
		today,
		selected,
		itemsOn,
		onSelect
	}: {
		today: Date;
		selected: Date;
		itemsOn: (d: Date) => DayItem[];
		onSelect: (d: Date) => void;
	} = $props();

	const dates = $derived(getWeekDates(selected));
</script>

<div class="week">
	{#each dates as d (d.getTime())}
		<button
			class={{ selected: isSameDay(d, selected), today: isSameDay(d, today) }}
			aria-pressed={isSameDay(d, selected)}
			aria-label="{formatDay(d)}, 일정 {itemsOn(d).length}개"
			onclick={() => onSelect(d)}
		>
			<span class={['dow', { sun: d.getDay() === 0, sat: d.getDay() === 6 }]}
				>{WEEKDAYS[d.getDay()]}</span
			>
			<span class="num">{d.getDate()}</span>
			<span class="dots">
				{#each toDots(itemsOn(d), 3) as tone (tone)}<i class="tone-{tone}"></i>{/each}
			</span>
		</button>
	{/each}
</div>

<style>
	.week {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
	}
	button {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		padding: 6px 0;
		background: transparent;
		border: none;
		border-radius: var(--radius-md);
	}
	button.selected {
		background: rgba(var(--planet-primary-rgb), 0.14);
	}
	.dow {
		color: var(--text-secondary);
		font-size: 0.75rem;
	}
	.sun {
		color: var(--sunday);
	}
	.sat {
		color: var(--saturday);
	}
	.num {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 32px;
		height: 32px;
		font-weight: 600;
	}
	.today .num {
		background: var(--planet-primary);
		border-radius: 50%;
		color: var(--text-on-primary);
	}
	.dots {
		display: flex;
		gap: 3px;
		height: 6px;
	}
	.dots i {
		width: 6px;
		height: 6px;
		background: var(--tone-dot);
		border-radius: 50%;
	}
</style>
