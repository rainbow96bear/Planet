<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import AccountPage from '$lib/components/AccountPage.svelte';
	import PersonLink from '$lib/components/PersonLink.svelte';
	import { toast } from '$lib/state/toast.svelte';
	import { acceptOrbiter, removeOrbiter } from '$lib/api/user';
	import type { Orbiter } from '$lib/types/user';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let busyId = $state<string | null>(null);
	let errorMessage = $state('');

	async function run(userid: string, action: (userid: string) => Promise<void>, done: string) {
		if (busyId) return;
		busyId = userid;
		errorMessage = '';
		try {
			await action(userid);
			await invalidateAll();
			toast.show(done);
		} catch (e) {
			errorMessage = e instanceof Error ? e.message : '처리에 실패했습니다.';
		} finally {
			busyId = null;
		}
	}

	function handleRemove(user: Orbiter) {
		if (confirm(`${user.nickname}님을 내보낼까요? 상대에게는 알리지 않습니다.`)) {
			run(user.user_id, removeOrbiter, `${user.nickname}님을 내보냈습니다.`);
		}
	}
</script>

<svelte:head><title>나를 Orbit한 사람 · Planet</title></svelte:head>

<AccountPage title="Orbit 관리">
	{#if errorMessage}<p class="alert" role="alert">{errorMessage}</p>{/if}

	<section>
		<h2 class="section-title">받은 요청 <span class="count">{data.requests.length}</span></h2>
		{#if data.requests.length === 0}
			<p class="none">기다리는 요청이 없습니다.</p>
		{:else}
			<ul class="list">
				{#each data.requests as user (user.user_id)}
					<li class="row">
						<PersonLink
							username={user.username}
							nickname={user.nickname}
							image={user.profile_image}
						/>
						<button
							class="btn primary"
							disabled={busyId !== null}
							onclick={() =>
								run(user.user_id, acceptOrbiter, `${user.nickname}님의 요청을 수락했습니다.`)}
							>수락</button
						>
						<button
							class="btn"
							disabled={busyId !== null}
							onclick={() => run(user.user_id, removeOrbiter, '요청을 거절했습니다.')}>거절</button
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
		{#if data.orbiters.length === 0}
			<p class="none">아직 없습니다. 내 프로필 주소를 친구에게 알려 주세요.</p>
		{:else}
			<ul class="list">
				{#each data.orbiters as user (user.user_id)}
					<li class="row">
						<PersonLink
							username={user.username}
							nickname={user.nickname}
							image={user.profile_image}
						/>
						<button class="btn" disabled={busyId !== null} onclick={() => handleRemove(user)}
							>내보내기</button
						>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
</AccountPage>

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
	.none {
		padding: var(--space-sm) 0;
		color: var(--text-secondary);
		font-size: 0.875rem;
	}
	.row {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
		padding: var(--space-sm) var(--space-md);
	}
</style>
