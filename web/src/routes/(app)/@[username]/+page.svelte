<script lang="ts">
	import { goto, invalidate, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { errorText } from '$lib/api/client';
	import { enterOrbit, leaveOrbit } from '$lib/api/user';
	import Calendar from '$lib/components/Calendar.svelte';
	import { unblockUser } from '$lib/api/safety';
	import ProfileHeader from '$lib/components/ProfileHeader.svelte';
	import SafetyMenu from '$lib/components/SafetyMenu.svelte';
	import { toast } from '$lib/state/toast.svelte';
	import type { OrbitStatus } from '$lib/types/user';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const profile = $derived(data.profile);
	let orbitStatus = $derived(data.profile.orbit_status);
	let calendar = $state<Calendar>();
	let busy = $state(false);
	let errorMessage = $state('');

	// Orbit 상태가 바뀌면 볼 수 있는 일정도 달라지므로 다시 불러온다.
	async function changeOrbit(action: () => Promise<OrbitStatus>) {
		busy = true;
		errorMessage = '';
		try {
			orbitStatus = await action();
			await invalidate('app:user'); // 사람 색은 내가 Orbit한 사람들로 나눈다
			await calendar?.reload();
		} catch (e) {
			errorMessage = errorText(e, '처리하지 못했습니다. 잠시 후 다시 시도해 주세요.');
		} finally {
			busy = false;
		}
	}

	async function handleEnter() {
		if (!data.user) {
			await goto(resolve('/login'));
			return;
		}
		await changeOrbit(async () => {
			const status = await enterOrbit(profile.id);
			toast.show(status === 'pending' ? 'Orbit을 요청했습니다.' : '이제 일정을 함께 봅니다.');
			return status;
		});
	}

	async function handleLeave() {
		if (orbitStatus === 'accepted') {
			const message = profile.orbit_approval
				? 'Orbit을 해제할까요? 다시 연결하려면 상대가 요청을 수락해야 합니다.'
				: 'Orbit을 해제할까요?';
			if (!confirm(message)) return;
		}
		await changeOrbit(async () => {
			await leaveOrbit(profile.id);
			return 'none';
		});
	}

	async function handleUnblock() {
		busy = true;
		errorMessage = '';
		try {
			await unblockUser(profile.id);
			await invalidateAll();
			toast.show('차단을 해제했습니다.');
		} catch (e) {
			errorMessage = errorText(e, '처리하지 못했습니다. 잠시 후 다시 시도해 주세요.');
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{profile.nickname} (@{profile.username}) · Planet</title></svelte:head>

<div class="page">
	<ProfileHeader
		{profile}
		{orbitStatus}
		{busy}
		onEnterOrbit={handleEnter}
		onLeaveOrbit={handleLeave}
		onUnblock={handleUnblock}
		menu={data.user && !profile.is_owner ? menu : undefined}
	/>
	{#snippet menu()}
		<SafetyMenu
			user={profile}
			target={{ type: 'user', id: profile.id }}
			blocked={profile.is_blocked}
			onBlocked={invalidateAll}
		/>
	{/snippet}
	{#if errorMessage}<p class="alert" role="alert">{errorMessage}</p>{/if}

	{#if profile.is_blocked}
		<div class="card empty">
			<strong>차단한 사용자입니다</strong>
			<span>차단을 해제하기 전에는 서로의 일정을 볼 수 없습니다.</span>
		</div>
	{:else}
		<!-- 다른 사람의 프로필로 이동하면 달력 상태를 새로 시작한다. -->
		{#key profile.id}
			<Calendar
				bind:this={calendar}
				userid={profile.id}
				isOwner={profile.is_owner}
				title={profile.is_owner ? '내 일정' : `${profile.nickname}님의 일정`}
				owner={profile.is_owner ? undefined : profile.nickname}
				initial={data.calendar}
			/>
		{/key}
	{/if}
</div>

<style>
	.alert {
		margin-bottom: var(--space-md);
	}
</style>
