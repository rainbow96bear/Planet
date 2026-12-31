<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { Feed } from '$lib/types/feed';
	import { formatDay, timeAgo } from '$lib/utils/date';
	import { personTone } from '$lib/utils/personTone';
	import Avatar from './Avatar.svelte';
	import ReactionButtons from './ReactionButtons.svelte';

	let { feed, onupdate }: { feed: Feed; onupdate: (patch: Partial<Feed>) => void } = $props();

	const ACTION: Record<Feed['type'], string> = {
		'event.created': '님이 일정을 추가했습니다',
		'event.completed': '님이 일정을 완료했습니다'
	};

	const tone = $derived(
		feed.actor_nickname === page.data.user?.nickname ? 'self' : personTone(feed.actor_nickname)
	);
	const startAt = $derived(new Date(feed.event_start_at));
	const clock = $derived(startAt.toTimeString().slice(0, 5));
</script>

<article class="card">
	<div class="who">
		<a class="person" href={resolve('/(app)/@[username]', { username: feed.actor_username })}>
			<Avatar name={feed.actor_nickname} src={feed.actor_profile_image} size={36} />
			<span class="action"><b>{feed.actor_nickname}</b>{ACTION[feed.type]}</span>
		</a>
		<time class="hint" datetime={feed.created_at}>{timeAgo(feed.created_at)}</time>
	</div>

	<a class="event tone-{tone}" href={resolve('/(app)/events/[id]', { id: feed.event_id })}>
		<div>
			<p class="title">{feed.event_title}</p>
			<p class="hint">{formatDay(startAt)}{clock === '00:00' ? '' : ` ${clock}`}</p>
		</div>
	</a>

	<ReactionButtons eventId={feed.event_id} reactions={feed} {onupdate} />
</article>

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-sm);
		padding: var(--space-md);
	}
	.who {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-sm);
	}
	.action {
		min-width: 0;
		overflow-wrap: anywhere;
		font-size: 0.875rem;
		line-height: 1.4;
	}
	time {
		flex-shrink: 0;
	}
	.event {
		display: block;
		padding: var(--space-2xs) var(--space-sm);
		border-left: 3px solid var(--tone-dot);
		border-radius: 2px;
	}
	@media (hover: hover) {
		.event:hover {
			background: var(--surface-hover);
		}
	}
	.event div {
		min-width: 0;
	}
	.title {
		overflow-wrap: anywhere;
		color: var(--text-primary);
		font-weight: 600;
		line-height: 1.4;
	}
</style>
