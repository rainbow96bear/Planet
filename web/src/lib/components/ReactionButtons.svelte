<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { addEventReaction, removeEventReaction } from '$lib/api/reaction';
	import type { Reactions, ReactionType } from '$lib/types/reaction';
	import { loginPath } from '$lib/utils/login';

	let {
		eventId,
		reactions,
		onupdate
	}: {
		eventId: string;
		reactions: Reactions;
		onupdate: (patch: Partial<Reactions>) => void;
	} = $props();

	const REACTIONS = [
		{ type: 'like', icon: '♥', label: '좋아요', on: 'is_liked', count: 'like_count' },
		{ type: 'cheer', icon: '🔥', label: '응원', on: 'is_cheered', count: 'cheer_count' }
	] as const satisfies { type: ReactionType; [key: string]: string }[];

	let pending = $state<ReactionType | null>(null);
	let failed = $state(false);

	async function toggle(reaction: (typeof REACTIONS)[number]) {
		if (!page.data.user) {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- 로그인 경로에 쿼리만 덧붙임
			await goto(loginPath(page.url.pathname));
			return;
		}
		if (pending) return;

		const { type, on, count } = reaction;
		const before = { [on]: reactions[on], [count]: reactions[count] };
		const next = !reactions[on];
		pending = type;
		failed = false;
		onupdate({ [on]: next, [count]: reactions[count] + (next ? 1 : -1) });
		try {
			await (next ? addEventReaction : removeEventReaction)(eventId, type);
		} catch {
			onupdate(before);
			failed = true;
		} finally {
			pending = null;
		}
	}
</script>

<div class="reactions">
	{#each REACTIONS as r (r.type)}
		<button
			class={r.type}
			aria-pressed={reactions[r.on]}
			aria-label="{r.label} {reactions[r.count]}"
			onclick={() => toggle(r)}
		>
			<span aria-hidden="true">{r.icon}</span>
			{r.label}
			{#if reactions[r.count] > 0}<b>{reactions[r.count]}</b>{/if}
		</button>
	{/each}
	{#if failed}<span class="hint" role="alert">반영하지 못했습니다.</span>{/if}
</div>

<style>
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
