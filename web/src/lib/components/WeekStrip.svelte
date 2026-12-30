<script lang="ts">
	import type { CalendarEvent, OrbitEvent } from '$lib/types/event';
	import { formatDay, getWeekDates, isSameDay } from '$lib/utils/date';

	let {
		selected,
		eventsOn,
		orbitEventsOn,
		onSelect
	}: {
		selected: Date;
		eventsOn: (d: Date) => CalendarEvent[];
		orbitEventsOn: (d: Date) => OrbitEvent[];
		onSelect: (d: Date) => void;
	} = $props();

	const WEEKDAYS = ['일', '월', '화', '수', '목', '금', '토'];
	const today = new Date();
	const dates = $derived(getWeekDates(selected));
</script>

<div class="week">
	{#each dates as d (d.getTime())}
		<button
			class:selected={isSameDay(d, selected)}
			class:today={isSameDay(d, today)}
			aria-pressed={isSameDay(d, selected)}
			aria-label={formatDay(d)}
			onclick={() => onSelect(d)}
		>
			<span class="dow" class:sun={d.getDay() === 0} class:sat={d.getDay() === 6}
				>{WEEKDAYS[d.getDay()]}</span
			>
			<span class="num">{d.getDate()}</span>
			<span class="dots">
				{#if eventsOn(d).length > 0}<i class="mine"></i>{/if}
				{#if orbitEventsOn(d).length > 0}<i class="orbit"></i>{/if}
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
		color: var(--danger-text);
	}
	.sat {
		color: var(--planet-primary-text);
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
		border-radius: 50%;
	}
	.mine {
		background: var(--planet-primary);
	}
	.orbit {
		background: var(--text-secondary);
	}
</style>
