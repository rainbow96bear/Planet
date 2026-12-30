<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { acceptOrbiter, removeOrbiter } from '$lib/api/user';
	import type { Orbiter } from '$lib/types/user';
	import type { PageData } from './$types';
	import './page.css';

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
	<a href={resolve(`/profile/${user.user_id}`)} class="person">
		{#if user.profile_image}
			<img src={user.profile_image} alt="" class="avatar" />
		{:else}
			<span class="avatar" aria-hidden="true">{user.nickname.charAt(0)}</span>
		{/if}
		<span class="names">
			<span class="nickname">{user.nickname}</span>
			<span class="username">@{user.username}</span>
		</span>
	</a>
{/snippet}

<div class="orbiters-container">
	{#if errorMessage}
		<p class="orbiters-error" role="alert">{errorMessage}</p>
	{/if}

	<section>
		<h1 class="orbiters-title">받은 요청 <span>{data.requests.length}</span></h1>
		{#if data.requests.length === 0}
			<p class="orbiters-empty">기다리는 요청이 없습니다.</p>
		{:else}
			<ul class="orbiters-list">
				{#each data.requests as user (user.user_id)}
					<li class="orbiters-item">
						{@render person(user)}
						<div class="actions">
							<button
								class="btn accept"
								disabled={busyId !== null}
								onclick={() => run(user.user_id, acceptOrbiter)}>수락</button
							>
							<button
								class="btn"
								disabled={busyId !== null}
								onclick={() => run(user.user_id, removeOrbiter)}>거절</button
							>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<section>
		<h2 class="orbiters-title">나를 Orbit한 사람 <span>{data.orbiters.length}</span></h2>
		<p class="orbiters-help">내가 'Orbit 공개'로 올린 일정을 볼 수 있습니다.</p>
		{#if data.orbiters.length === 0}
			<p class="orbiters-empty">아직 없습니다.</p>
		{:else}
			<ul class="orbiters-list">
				{#each data.orbiters as user (user.user_id)}
					<li class="orbiters-item">
						{@render person(user)}
						<div class="actions">
							<button class="btn" disabled={busyId !== null} onclick={() => handleRemove(user)}
								>내보내기</button
							>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
</div>
