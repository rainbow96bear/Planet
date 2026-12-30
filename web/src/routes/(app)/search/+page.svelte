<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import Avatar from '$lib/components/Avatar.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let query = $derived(data.q);
</script>

<svelte:head><title>{data.q ? `${data.q} 검색` : '사용자 검색'} · Planet</title></svelte:head>

<div class="page narrow">
	<div class="page-head"><h1 class="page-title">사용자 검색</h1></div>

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
					<a class="person" href={resolve('/(app)/@[username]', { username: user.username })}>
						<Avatar name={user.nickname} src={user.profile_image} />
						<span class="person-text"
							><span>{user.nickname}</span><span>@{user.username}</span></span
						>
						{#if user.is_orbiting}<span class="hint orbiting">Orbit 중</span>{/if}
					</a>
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
	.person {
		padding: var(--space-sm) var(--space-md);
	}
	.person:hover {
		background: var(--surface-hover);
	}
	.orbiting {
		margin-left: auto;
		white-space: nowrap;
	}
</style>
