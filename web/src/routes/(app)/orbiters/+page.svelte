<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { acceptOrbiter, leaveOrbit, removeOrbiter } from '$lib/api/user';
	import AccountPage from '$lib/components/AccountPage.svelte';
	import InviteButton from '$lib/components/InviteButton.svelte';
	import UserSection from '$lib/components/UserSection.svelte';
	import { createUserAction } from '$lib/state/userAction.svelte';
	import type { ListedUser } from '$lib/types/user';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const action = createUserAction();

	function openTab(tab: PageData['tab']) {
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()한 경로에 쿼리만 덧붙임
		goto(resolve('/orbiters') + (tab === 'orbiting' ? '?tab=orbiting' : ''), {
			replaceState: true,
			keepFocus: true
		});
	}

	function remove(user: ListedUser) {
		if (!confirm(`${user.nickname}님을 내보낼까요? 상대에게는 알리지 않습니다.`)) return;
		action.run(() => removeOrbiter(user.user_id), `${user.nickname}님을 내보냈습니다.`);
	}

	function leave(user: ListedUser) {
		const message = `${user.nickname}님의 Orbit을 해제할까요? 내 달력에서 이 사람의 일정이 사라집니다.`;
		if (!confirm(message)) return;
		action.run(() => leaveOrbit(user.user_id), `${user.nickname}님의 Orbit을 해제했습니다.`);
	}
</script>

<svelte:head><title>Orbit 관리 · Planet</title></svelte:head>

<AccountPage title="Orbit 관리">
	<div class="segmented" role="group" aria-label="목록 종류">
		<button aria-pressed={data.tab === 'orbiters'} onclick={() => openTab('orbiters')}
			>나를 Orbit한 사람</button
		>
		<button aria-pressed={data.tab === 'orbiting'} onclick={() => openTab('orbiting')}
			>내가 Orbit한 사람</button
		>
	</div>
	{#if action.error}<p class="alert" role="alert">{action.error}</p>{/if}

	{#if data.tab === 'orbiters'}
		<section class="card invite">
			<div>
				<h2 class="section-title">친구 초대하기</h2>
				<p class="hint">
					{page.data.user?.orbit_approval
						? '이 링크로 가입한 친구가 나에게 Orbit을 요청합니다.'
						: '이 링크로 가입한 친구는 바로 나를 Orbit합니다.'}
				</p>
			</div>
			<div><InviteButton /></div>
		</section>
		<UserSection title="받은 요청" users={data.pending}>
			{#snippet empty()}기다리는 요청이 없습니다.{/snippet}
			{#snippet actions(user)}
				<button
					class="btn primary"
					disabled={action.busy}
					onclick={() =>
						action.run(
							() => acceptOrbiter(user.user_id),
							`${user.nickname}님의 요청을 수락했습니다.`
						)}>수락</button
				>
				<button
					class="btn"
					disabled={action.busy}
					onclick={() => action.run(() => removeOrbiter(user.user_id), '요청을 거절했습니다.')}
					>거절</button
				>
			{/snippet}
		</UserSection>
		<UserSection
			title="나를 Orbit한 사람"
			hint="내가 'Orbit 공개'로 올린 일정을 볼 수 있습니다."
			users={data.accepted}
		>
			{#snippet empty()}아직 없습니다. 초대 링크를 친구에게 보내 보세요.{/snippet}
			{#snippet actions(user)}
				<button class="btn" disabled={action.busy} onclick={() => remove(user)}>내보내기</button>
			{/snippet}
		</UserSection>
	{:else}
		{#if data.pending.length > 0}
			<UserSection title="보낸 요청" hint="상대가 수락하기를 기다립니다." users={data.pending}>
				{#snippet empty()}{/snippet}
				{#snippet actions(user)}
					<button
						class="btn"
						disabled={action.busy}
						onclick={() => action.run(() => leaveOrbit(user.user_id), '요청을 취소했습니다.')}
						>요청 취소</button
					>
				{/snippet}
			</UserSection>
		{/if}
		<UserSection
			title="내가 Orbit한 사람"
			hint="이 사람들의 일정이 내 달력에 함께 표시됩니다."
			users={data.accepted}
		>
			{#snippet empty()}
				아직 없습니다. <a href={resolve('/search')}>사람 찾아보기</a>
			{/snippet}
			{#snippet actions(user)}
				<button class="btn" disabled={action.busy} onclick={() => leave(user)}>해제</button>
			{/snippet}
		</UserSection>
	{/if}
</AccountPage>

<style>
	@media (max-width: 640px) {
		.segmented {
			display: flex;
		}
		.segmented button {
			flex: 1;
		}
	}
	.invite {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-sm);
		margin-top: var(--space-md);
		padding: var(--space-md);
	}
	.alert {
		margin-top: var(--space-md);
	}
</style>
