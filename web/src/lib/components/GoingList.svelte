<script lang="ts">
	import type { EventDetail } from '$lib/types/event';
	import PersonLink from './PersonLink.svelte';

	let { event }: { event: EventDetail } = $props();

	// 이름을 볼 수 없는 사람의 수. 나도 이름 대신 '나'로 센다.
	const others = $derived(
		Math.max(event.going_count - event.going_people.length - (event.is_going ? 1 : 0), 0)
	);
	const rest = $derived(
		!event.is_going ? `${others}명` : others > 0 ? `나와 다른 ${others}명` : '나'
	);
</script>

{#if event.going_count > 0}
	<section>
		<h2 class="section-title">가는 사람 <span class="count">{event.going_count}</span></h2>
		{#if event.going_people.length > 0}
			<ul>
				{#each event.going_people as person (person.username)}
					<li>
						<PersonLink
							username={person.username}
							nickname={person.nickname}
							image={person.profile_image}
							size={32}
						/>
					</li>
				{/each}
			</ul>
			{#if event.is_going || others > 0}<p class="hint">그리고 {rest}</p>{/if}
		{:else}
			<p class="hint">
				{event.is_going && others === 0 ? '내가 갑니다.' : `${rest}이 갑니다.`}
				{#if others > 0}내가 Orbit한 사람이 가면 이름이 보입니다.{/if}
			</p>
		{/if}
	</section>
{/if}

<style>
	ul {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
		gap: var(--space-xs);
		margin: var(--space-xs) 0 0;
		padding: 0;
		list-style: none;
	}
	li {
		min-width: 0;
	}
	.hint {
		margin-top: var(--space-2xs);
	}
</style>
