<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { addEventReaction, removeEventReaction } from '$lib/api/reaction';
	import type { Feed } from '$lib/types/feed';
	import type { ReactionType } from '$lib/types/reaction';
	import { formatDay, timeAgo } from '$lib/utils/date';
	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';

	let { feed, onupdate }: { feed: Feed; onupdate: (patch: Partial<Feed>) => void } = $props();

	const ACTION: Record<Feed['type'], string> = {
		'event.created': '님이 일정을 추가했습니다',
		'event.completed': '님이 일정을 완료했습니다'
	};

	const REACTIONS = [
		{ type: 'like', icon: '♥', label: '좋아요', on: 'is_liked', count: 'like_count' },
		{ type: 'cheer', icon: '🔥', label: '응원', on: 'is_cheered', count: 'cheer_count' }
	] as const satisfies { type: ReactionType; [key: string]: string }[];

	const startAt = $derived(new Date(feed.event_start_at));
	const clock = $derived(startAt.toTimeString().slice(0, 5));

	let pending = $state<ReactionType | null>(null);
	let failed = $state(false);

	async function toggle(reaction: (typeof REACTIONS)[number]) {
		if (!page.data.user) {
			await goto(resolve('/login'));
			return;
		}
		if (pending) return;

		const { type, on, count } = reaction;
		const before = { [on]: feed[on], [count]: feed[count] };
		const next = !feed[on];
		pending = type;
		failed = false;
		onupdate({ [on]: next, [count]: feed[count] + (next ? 1 : -1) });
		try {
			await (next ? addEventReaction : removeEventReaction)(feed.event_id, type);
		} catch {
			onupdate(before);
			failed = true;
		} finally {
			pending = null;
		}
	}
</script>

<article class="card">
	<div class="who">
		<a class="person" href={resolve('/(app)/@[username]', { username: feed.actor_username })}>
			<Avatar name={feed.actor_nickname} src={feed.actor_profile_image} size={36} />
			<span class="action"><b>{feed.actor_nickname}</b>{ACTION[feed.type]}</span>
		</a>
		<time class="hint" datetime={feed.created_at}>{timeAgo(feed.created_at)}</time>
	</div>

	<div class="event">
		<Icon name="calendar" size={18} />
		<div>
			<p class="title">{feed.event_title}</p>
			<p class="hint">{formatDay(startAt)}{clock === '00:00' ? '' : ` ${clock}`}</p>
		</div>
	</div>

	<div class="reactions">
		{#each REACTIONS as r (r.type)}
			<button
				class={r.type}
				aria-pressed={feed[r.on]}
				aria-label="{r.label} {feed[r.count]}"
				onclick={() => toggle(r)}
			>
				<span aria-hidden="true">{r.icon}</span>
				{r.label}
				{#if feed[r.count] > 0}<b>{feed[r.count]}</b>{/if}
			</button>
		{/each}
		{#if failed}<span class="hint" role="alert">반영하지 못했습니다.</span>{/if}
	</div>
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
		display: flex;
		gap: var(--space-sm);
		padding: var(--space-sm);
		background: var(--surface-alt);
		border-radius: var(--radius-md);
		color: var(--planet-primary-text);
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
	.reactions {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
	}
	.reactions button {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 36px;
		padding: 0 var(--space-sm);
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: 999px;
		color: var(--text-secondary);
		font-size: 0.8125rem;
	}
	.reactions button:hover {
		background: var(--surface-hover);
	}
	.like[aria-pressed='true'] {
		background: rgba(var(--planet-secondary-rgb), 0.1);
		border-color: rgba(var(--planet-secondary-rgb), 0.4);
		color: var(--danger-text);
	}
	.cheer[aria-pressed='true'] {
		background: rgba(var(--planet-highlight-rgb), 0.18);
		border-color: rgba(var(--planet-highlight-rgb), 0.6);
		color: #7a5700;
	}
	@media (max-width: 640px) {
		.reactions button {
			min-height: var(--tap);
			padding: 0 var(--space-md);
		}
	}
</style>
