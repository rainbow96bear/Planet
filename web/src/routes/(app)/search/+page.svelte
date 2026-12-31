<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import ErrorNumber from '$lib/components/ErrorNumber.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import PageHead from '$lib/components/PageHead.svelte';
	import PersonLink from '$lib/components/PersonLink.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let query = $derived(data.q);
</script>

<svelte:head><title>{data.q ? `${data.q} 검색` : '사용자 검색'} · Planet</title></svelte:head>

<div class="page narrow">
	<PageHead title="사용자 검색" />

	<form class="search" role="search" data-sveltekit-keepfocus>
		<input
			class="input"
			type="search"
			name="q"
			bind:value={query}
			placeholder="닉네임 또는 아이디"
			aria-label="닉네임 또는 아이디"
			enterkeyhint="search"
			autocomplete="off"
		/>
		<button class="btn primary">검색</button>
	</form>

	{#if data.users === null}
		<div class="empty">
			<strong>검색하지 못했습니다</strong>
			<ErrorNumber of={data.ref} />
			<button class="btn" onclick={() => invalidateAll()}>다시 시도</button>
		</div>
	{:else if !data.q}
		<p class="empty">일정을 함께 보고 싶은 사람을 찾아보세요.</p>
	{:else if data.users.length === 0}
		<div class="empty">
			<strong>'{data.q}' 검색 결과가 없습니다</strong>
			<span>닉네임이나 아이디를 다시 확인해 주세요.</span>
		</div>
	{:else}
		<p class="hint result">검색 결과 {data.users.length}명</p>
		<ul class="list">
			{#each data.users as user (user.userid)}
				<li>
					<PersonLink
						username={user.username}
						nickname={user.nickname}
						image={user.profile_image}
					/>
					{#if user.is_orbiting}<span class="hint">Orbit 중</span>{/if}
					<Icon name="right" size={18} />
				</li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.search {
		display: flex;
		gap: var(--space-xs);
		margin-bottom: var(--space-md);
	}
	.search .btn {
		min-height: 44px;
	}
	.result {
		margin-bottom: var(--space-xs);
	}
	li {
		display: flex;
		position: relative;
		align-items: center;
		gap: var(--space-xs);
		padding: var(--space-sm) var(--space-md);
		color: var(--text-secondary);
	}
	@media (hover: hover) {
		li:hover {
			background: var(--surface-hover);
		}
	}
	/* 줄 전체를 누를 수 있게 한다. */
	li :global(.person::after) {
		content: '';
		position: absolute;
		inset: 0;
	}
	li :global(.person-text > :first-child) {
		color: var(--text-primary);
	}
</style>
