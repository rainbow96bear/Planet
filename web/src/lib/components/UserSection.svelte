<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { ListedUser } from '$lib/types/user';
	import PersonLink from './PersonLink.svelte';

	let {
		title,
		hint,
		users,
		empty,
		actions
	}: {
		title: string;
		hint?: string;
		users: ListedUser[];
		// 아무도 없을 때 보여줄 내용
		empty: Snippet;
		// 각 사람 옆에 놓을 버튼
		actions: Snippet<[ListedUser]>;
	} = $props();
</script>

<section>
	<h2 class="section-title">{title} <span class="count">{users.length}</span></h2>
	{#if hint}<p class="hint">{hint}</p>{/if}
	{#if users.length === 0}
		<p class="none">{@render empty()}</p>
	{:else}
		<ul class="list">
			{#each users as user (user.user_id)}
				<li>
					<PersonLink
						username={user.username}
						nickname={user.nickname}
						image={user.profile_image}
					/>
					{@render actions(user)}
				</li>
			{/each}
		</ul>
	{/if}
</section>

<style>
	section {
		display: flex;
		flex-direction: column;
		gap: var(--space-xs);
		margin-top: var(--space-md);
	}
	section + :global(section) {
		margin-top: var(--space-2xl);
	}
	.none {
		padding: var(--space-sm) 0;
		color: var(--text-secondary);
		font-size: 0.875rem;
	}
	.none :global(a) {
		color: var(--planet-primary-text);
		font-weight: 600;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	li {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
		padding: var(--space-sm) var(--space-md);
	}
</style>
