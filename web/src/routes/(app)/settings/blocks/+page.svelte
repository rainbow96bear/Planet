<script lang="ts">
	import { resolve } from '$app/paths';
	import { unblockUser } from '$lib/api/safety';
	import AccountPage from '$lib/components/AccountPage.svelte';
	import UserSection from '$lib/components/UserSection.svelte';
	import { createUserAction } from '$lib/state/userAction.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const action = createUserAction();
</script>

<svelte:head><title>차단한 사람 · Planet</title></svelte:head>

<AccountPage
	title="차단 관리"
	back={resolve('/settings/profile')}
	backLabel="프로필 수정으로 돌아가기"
>
	{#if action.error}<p class="alert" role="alert">{action.error}</p>{/if}
	<UserSection
		title="차단한 사람"
		hint="서로의 일정을 볼 수 없고 Orbit할 수 없습니다. 차단을 해제해도 이전 Orbit은 돌아오지 않습니다."
		users={data.blocked}
	>
		{#snippet empty()}차단한 사람이 없습니다.{/snippet}
		{#snippet actions(user)}
			<button
				class="btn"
				disabled={action.busy}
				onclick={() =>
					action.run(() => unblockUser(user.user_id), `${user.nickname}님의 차단을 해제했습니다.`)}
				>차단 해제</button
			>
		{/snippet}
	</UserSection>
</AccountPage>
