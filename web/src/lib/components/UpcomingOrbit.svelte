<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { getOrbitEventsByMonth } from '$lib/api/event';
	import type { OrbitEvent } from '$lib/types/event';
	import { formatDay } from '$lib/utils/date';
	import { formatTimeRange } from '$lib/utils/schedule';
	import Avatar from './Avatar.svelte';

	const MAX = 5;

	// null은 아직 불러오지 않았거나 실패한 것. 곁들이는 정보라 실패하면 조용히 숨긴다.
	let events = $state<OrbitEvent[] | null>(null);

	onMount(async () => {
		const now = new Date();
		const next = new Date(now.getFullYear(), now.getMonth() + 1, 1);
		try {
			const months = await Promise.all(
				[now, next].map((d) => getOrbitEventsByMonth(d.getFullYear(), d.getMonth() + 1))
			);
			events = months
				.flat()
				.filter((e) => new Date(e.end_at) > now)
				.sort((a, b) => a.start_at.localeCompare(b.start_at))
				.slice(0, MAX);
		} catch (e) {
			console.error(e);
		}
	});
</script>

{#if events}
	<section>
		<h2 class="section-title">다가오는 Orbit 일정</h2>
		{#if events.length === 0}
			<p class="hint">Orbit한 사람이 일정을 공유하면 여기에 먼저 보입니다.</p>
		{:else}
			<ul class="list">
				{#each events as event (event.id)}
					<li>
						<a href={resolve('/(app)/events/[id]', { id: event.id })}>
							<Avatar name={event.nickname} src={event.profile_image} size={32} />
							<span class="person-text">
								<span>{event.title}</span>
								<span
									>{formatDay(new Date(event.start_at))}
									{formatTimeRange(event.start_at, event.end_at)}</span
								>
							</span>
						</a>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}

<style>
	section {
		display: flex;
		flex-direction: column;
		gap: var(--space-xs);
	}
	a {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		padding: var(--space-sm) var(--space-md);
	}
	@media (hover: hover) {
		a:hover {
			background: var(--surface-hover);
		}
	}
</style>
