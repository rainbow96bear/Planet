<script lang="ts">
	import { untrack } from 'svelte';
	import { goto, invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { errorText } from '$lib/api/client';
	import { logout } from '$lib/api/auth';
	import { deleteProfileImage, updateProfile, uploadProfileImage } from '$lib/api/user';
	import AccountPage from '$lib/components/AccountPage.svelte';
	import AccountType from '$lib/components/AccountType.svelte';
	import Avatar from '$lib/components/Avatar.svelte';
	import DeleteAccountModal from '$lib/components/DeleteAccountModal.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import InstallCard from '$lib/components/InstallCard.svelte';
	import LegalLinks from '$lib/components/LegalLinks.svelte';
	import { toast } from '$lib/state/toast.svelte';
	import { validateNickname } from '$lib/utils/validation';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const user = $derived(data.user);
	const profilePath = $derived(resolve('/(app)/@[username]', { username: user.username }));

	let nickname = $state(untrack(() => data.user.nickname));
	let orbitApproval = $state(untrack(() => data.user.orbit_approval));

	let busy = $state<'save' | 'image' | 'logout' | null>(null);
	let error = $state('');
	let deleting = $state(false);

	const MAX_IMAGE_SIZE = 5 * 1024 * 1024; // 5MB

	// 한 번에 하나씩 처리하고, 오류는 같은 자리에 보여준다.
	async function run(kind: NonNullable<typeof busy>, action: () => Promise<void>) {
		if (busy) return;
		busy = kind;
		error = '';
		try {
			await action();
		} catch (e) {
			error = errorText(e, '처리하지 못했습니다. 잠시 후 다시 시도해 주세요.');
		} finally {
			busy = null;
		}
	}

	function handleImage(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = ''; // 같은 파일을 다시 고를 수 있게 비운다
		if (!file) return;
		if (!file.type.startsWith('image/')) error = '이미지 파일만 올릴 수 있습니다.';
		else if (file.size > MAX_IMAGE_SIZE) error = '이미지 크기는 5MB 이하여야 합니다.';
		else uploadImage(file);
	}

	function uploadImage(file: File) {
		run('image', async () => {
			await uploadProfileImage(user.id, file);
			await invalidate('app:user');
			toast.show('사진을 바꿨습니다.');
		});
	}

	function handleRemoveImage() {
		run('image', async () => {
			await deleteProfileImage(user.id);
			await invalidate('app:user');
		});
	}

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		error = validateNickname(nickname.trim());
		if (error) return;
		run('save', async () => {
			await updateProfile(user.id, { nickname: nickname.trim(), orbit_approval: orbitApproval });
			await invalidate('app:user');
			toast.show('저장했습니다.');
		});
	}

	function handleLogout() {
		run('logout', async () => {
			await logout();
			await goto(resolve('/'), { invalidateAll: true });
		});
	}
</script>

<svelte:head><title>프로필 수정 · Planet</title></svelte:head>

<AccountPage title="프로필 수정" back={profilePath} backLabel="프로필로 돌아가기">
	<form class="card form" onsubmit={handleSubmit} novalidate>
		<div class="photo">
			<Avatar name={user.nickname} src={user.profile_image} size={72} />
			<div class="photo-actions">
				{#if data.canUploadImage}
					<label class={['btn', { off: busy !== null }]}>
						{#if busy === 'image'}<span class="spinner"></span>{/if}
						사진 변경
						<input
							class="sr-only"
							type="file"
							accept="image/jpeg,image/png,image/webp,image/gif"
							onchange={handleImage}
							disabled={busy !== null}
						/>
					</label>
				{/if}
				{#if user.profile_image}
					<button
						type="button"
						class="btn danger"
						onclick={handleRemoveImage}
						disabled={busy !== null}>삭제</button
					>
				{/if}
			</div>
		</div>

		<label class="field">
			<span class="field-label">아이디</span>
			<input class="input" value={user.username} disabled />
			<span class="hint">아이디는 변경할 수 없습니다.</span>
		</label>

		<label class="field">
			<span class="field-label">닉네임</span>
			<input class="input" bind:value={nickname} maxlength={20} autocomplete="nickname" />
			<span class="hint">한글, 영문, 숫자, 언더바 2~20자</span>
		</label>

		<div>
			<AccountType bind:approval={orbitApproval} />
			{#if user.orbit_approval && !orbitApproval}
				<p class="hint note">저장하면 받은 요청이 모두 수락됩니다.</p>
			{:else if !user.orbit_approval && orbitApproval}
				<p class="hint note">
					이미 나를 Orbit한 사람은 그대로 남습니다. <a href={resolve('/orbiters')}>목록</a>에서
					내보낼 수 있습니다.
				</p>
			{/if}
		</div>

		{#if error}<p class="alert" role="alert">{error}</p>{/if}

		<button class="btn primary block save" disabled={busy !== null}>
			{#if busy === 'save'}<span class="spinner"></span>{/if}
			저장
		</button>
	</form>

	<a class="card link phone" href={resolve('/settings/notifications')}>
		<Icon name="bell" />
		<span class="field-label">알림 설정</span>
		<Icon name="right" size={18} />
	</a>
	<a class="card link phone" href={resolve('/settings/blocks')}>
		<Icon name="block" />
		<span class="field-label">차단 관리</span>
		<Icon name="right" size={18} />
	</a>

	<div class="install"><InstallCard /></div>

	<div class="account">
		<button class="btn ghost" onclick={handleLogout} disabled={busy !== null}>로그아웃</button>
		<button class="btn danger" onclick={() => (deleting = true)} disabled={busy !== null}
			>계정 삭제</button
		>
	</div>
	<LegalLinks />
</AccountPage>

{#if deleting}
	<DeleteAccountModal username={user.username} onClose={() => (deleting = false)} />
{/if}

<style>
	.photo,
	.photo-actions {
		display: flex;
		align-items: center;
		gap: var(--space-md);
	}
	.photo-actions {
		gap: var(--space-2xs);
	}
	.photo label:focus-within {
		outline: 2px solid var(--planet-primary-text);
		outline-offset: 2px;
	}
	.off {
		opacity: 0.5;
	}
	.link {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		min-height: 56px;
		margin-top: var(--space-md);
		padding: 0 var(--space-md);
		color: var(--text-secondary);
	}
	@media (hover: hover) {
		.link:hover {
			background: var(--surface-hover);
		}
	}
	.link .field-label {
		flex: 1;
		color: var(--text-primary);
	}
	.note {
		margin-top: var(--space-xs);
	}
	.note a {
		color: var(--planet-primary-text);
		font-weight: 600;
	}
	.save {
		align-self: flex-end;
	}
	@media (min-width: 641px) {
		.save {
			width: auto;
			min-width: 120px;
			min-height: 44px;
		}
	}
	/* PC에서는 왼쪽 메뉴에 있다. */
	@media (min-width: 901px) {
		.phone {
			display: none;
		}
	}
	.install {
		margin-top: var(--space-md);
	}
	.account {
		display: flex;
		justify-content: center;
		gap: var(--space-xs);
		margin-top: var(--space-md);
	}
</style>
