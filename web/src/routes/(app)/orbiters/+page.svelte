<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import Avatar from '$lib/components/Avatar.svelte';
	import { acceptOrbiter, removeOrbiter } from '$lib/api/user';
	import type { Orbiter } from '$lib/types/user';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let busyId = $state<string | null>(null);
	let errorMessage = $state('');

	async function run(userid: string, action: (userid: string) => Promise<void>) {
		if (busyId) return;
		busyId = userid;
		errorMessage = '';
		try {
			await action(userid);
			await invalidateAll();
		} catch (e) {
			errorMessage = e instanceof Error ? e.message : '처리에 실패했습니다.';
		} finally {
			busyId = null;
		}
	}

	function handleRemove(user: Orbiter) {
		if (confirm(`${user.nickname}님을 내보낼까요? 상대에게는 알리지 않습니다.`)) {
			run(user.user_id, removeOrbiter);
		}
	}
</script>

<svelte:head><title>나를 Orbit한 사람 · Planet</title></svelte:head>

{#snippet person(user: Orbiter)}
	<a href={resolve('/(app)/@[username]', { username: user.username })} class="person">
		<Avatar name={user.nickname} src={user.profile_image} />
		<span class="person-text"><span>{user.nickname}</span><span>@{user.username}</span></span>
	</a>
{/snippet}

<div class="page narrow">
	<div class="page-head"><h1 class="page-title">Orbit 관리</h1></div>

	{#if errorMessage}<p class="alert" role="alert">{errorMessage}</p>{/if}

	<section>
		<h2 class="section-title">받은 요청 <span class="count">{data.requests.length}</span></h2>
		{#if data.requests.length === 0}
			<p class="hint">기다리는 요청이 없습니다.</p>
		{:else}
			<ul class="list">
				{#each data.requests as user (user.user_id)}
					<li class="row">
						{@render person(user)}
						<button
							class="btn primary"
							disabled={busyId !== null}
							onclick={() => run(user.user_id, acceptOrbiter)}>수락</button
						>
						<button
							class="btn"
							disabled={busyId !== null}
							onclick={() => run(user.user_id, removeOrbiter)}>거절</button
						>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<section>
		<h2 class="section-title">
			나를 Orbit한 사람 <span class="count">{data.orbiters.length}</span>
		</h2>
		<p class="hint">내가 'Orbit 공개'로 올린 일정을 볼 수 있습니다.</p>
		{#if data.orbiters.length > 0}
			<ul class="list">
				{#each data.orbiters as user (user.user_id)}
					<li class="row">
						{@render person(user)}
						<button class="btn" disabled={busyId !== null} onclick={() => handleRemove(user)}
							>내보내기</button
						>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
</div>

<style>
	section {
		display: flex;
		flex-direction: column;
		gap: var(--space-xs);
		margin-top: var(--space-md);
	}
	section + section {
		margin-top: var(--space-2xl);
	}
	.row {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
		padding: var(--space-sm) var(--space-md);
	}
</style>
