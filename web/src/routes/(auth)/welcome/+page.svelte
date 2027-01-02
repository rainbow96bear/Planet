<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { onDestroy } from 'svelte';
	import { ApiError, errorText } from '$lib/api/client';
	import { createOAuthUser, checkUsername } from '$lib/api/auth';
	import { validateNickname } from '$lib/utils/validation';
	import AccountType from '$lib/components/AccountType.svelte';
	import Avatar from '$lib/components/Avatar.svelte';
	import TermsAgreement from '$lib/components/TermsAgreement.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let username = $state('');
	let nickname = $state('');
	let error = $state('');
	let loading = $state(false);
	let usernameMsg = $state('');
	let usernameOk = $state(false);
	let nicknameMsg = $state('');
	let orbitApproval = $state(false);
	let agreeTerms = $state(false);
	let agreePrivacy = $state(false);

	let profileImageFile = $state<File | null>(null);
	let profileImagePreview = $state<string | null>(null);
	let profileImageError = $state('');

	const MAX_PROFILE_IMAGE_SIZE = 5 * 1024 * 1024; // 5MB

	let debounceTimer: ReturnType<typeof setTimeout>;
	let usernameCheckId = 0; // 레이스 컨디션 방지용 토큰

	onDestroy(() => {
		clearTimeout(debounceTimer);
		if (profileImagePreview) URL.revokeObjectURL(profileImagePreview);
	});

	function onUsernameInput() {
		username = username.replace(/[^a-zA-Z0-9_]/g, '');
		usernameMsg = '';
		usernameOk = false;
		clearTimeout(debounceTimer);
		if (username.length < 4) {
			usernameMsg = '최소 4자리 이상 입력해주세요.';
			return;
		}
		const myCheckId = ++usernameCheckId;
		debounceTimer = setTimeout(async () => {
			try {
				const res = await checkUsername(username);
				if (myCheckId !== usernameCheckId) return; // 더 최신 입력이 있으면 이 결과는 버림
				usernameOk = res.available;
				usernameMsg = res.available ? '사용 가능한 아이디입니다.' : '이미 사용 중인 아이디입니다.';
			} catch (e) {
				if (myCheckId !== usernameCheckId) return;
				usernameMsg = errorText(e, '아이디를 확인하지 못했습니다.');
			}
		}, 500);
	}

	function onNicknameInput() {
		nicknameMsg = validateNickname(nickname);
	}

	function onProfileImageChange(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		input.value = ''; // 같은 파일 재선택 가능하도록 초기화
		if (!file) return;

		profileImageError = '';

		if (!file.type.startsWith('image/')) {
			profileImageError = '이미지 파일만 업로드 가능합니다.';
			return;
		}
		if (file.size > MAX_PROFILE_IMAGE_SIZE) {
			profileImageError = '이미지 크기는 5MB 이하여야 합니다.';
			return;
		}

		if (profileImagePreview) URL.revokeObjectURL(profileImagePreview);
		profileImageFile = file;
		profileImagePreview = URL.createObjectURL(file);
	}

	function removeProfileImage() {
		if (profileImagePreview) URL.revokeObjectURL(profileImagePreview);
		profileImageFile = null;
		profileImagePreview = null;
		profileImageError = '';
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
		if (!usernameOk) {
			error = '아이디 중복 확인이 필요합니다.';
			return;
		}
		const nicknameError = validateNickname(nickname);
		if (nicknameError) {
			error = nicknameError;
			return;
		}
		if (!agreeTerms || !agreePrivacy) {
			error = '필수 약관에 모두 동의해주세요.';
			return;
		}
		error = '';
		loading = true;
		try {
			// 가입 요청 하나에 이미지까지 함께 전송 (multipart/form-data)
			const { next } = await createOAuthUser(
				{ username, nickname, orbitApproval, agreeTerms, agreePrivacy },
				profileImageFile
			);
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- 서버가 확인한 우리 사이트의 주소
			await goto(next, { invalidateAll: true });
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) {
				error = '로그인 정보가 만료됐습니다. 처음부터 다시 로그인해 주세요.';
			} else {
				error = errorText(e, '가입하지 못했습니다. 잠시 후 다시 시도해 주세요.');
			}
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head><title>프로필 만들기 · Planet</title></svelte:head>

<div class="card">
	<h1 class="page-title">프로필 만들기</h1>
	{#if data.invitedBy}<p class="hint">@{data.invitedBy}님의 초대로 가입합니다.</p>{/if}

	<form class="form" onsubmit={handleSubmit} novalidate>
		{#if data.canUploadImage}
			<div class="photo">
				<Avatar name={nickname || '?'} src={profileImagePreview} size={72} />
				<label class="btn">
					{profileImagePreview ? '사진 변경' : '사진 추가 (선택)'}
					<input
						class="sr-only"
						type="file"
						accept="image/jpeg,image/png,image/webp,image/gif"
						onchange={onProfileImageChange}
					/>
				</label>
				{#if profileImagePreview}
					<button type="button" class="btn danger" onclick={removeProfileImage}>삭제</button>
				{/if}
			</div>
		{/if}
		{#if profileImageError}<p class="alert" role="alert">{profileImageError}</p>{/if}

		<label class="field">
			<span class="field-label">아이디</span>
			<input
				class="input"
				bind:value={username}
				oninput={onUsernameInput}
				maxlength={20}
				autocomplete="username"
				autocapitalize="none"
				spellcheck="false"
				aria-describedby="username-help"
			/>
			<span id="username-help" class={['hint', { ok: usernameOk }]} aria-live="polite"
				>{usernameMsg || '영문, 숫자, 언더바 4~20자. 나중에 바꿀 수 없습니다.'}</span
			>
		</label>

		<label class="field">
			<span class="field-label">닉네임</span>
			<input
				class="input"
				bind:value={nickname}
				oninput={onNicknameInput}
				maxlength={20}
				autocomplete="nickname"
				aria-describedby="nickname-help"
			/>
			<span id="nickname-help" class="hint" aria-live="polite"
				>{nicknameMsg || '한글, 영문, 숫자, 언더바 2~20자'}</span
			>
		</label>

		<div>
			<AccountType bind:approval={orbitApproval} />
			<p class="hint note">
				새 일정은 '나만 보기'로 시작하며, 일정마다 바꿀 수 있습니다. 계정 공개는 나중에 설정에서
				바꿀 수 있습니다.
			</p>
		</div>

		<TermsAgreement bind:agreeTerms bind:agreePrivacy />

		{#if error}<p class="alert" role="alert">{error}</p>{/if}

		<button class="btn primary block" disabled={loading}>
			{#if loading}<span class="spinner"></span>{/if}
			시작하기
		</button>
	</form>
</div>

<p class="hint footer">이미 계정이 있나요? <a href={resolve('/login')}>로그인</a></p>

<style>
	.card {
		padding: var(--space-xl);
	}
	.form {
		margin-top: var(--space-lg);
	}
	.photo {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
	}
	.photo label:focus-within {
		outline: 2px solid var(--planet-primary-text);
		outline-offset: 2px;
	}
	.note {
		margin-top: var(--space-xs);
	}
	.ok {
		color: var(--planet-primary-text);
	}
	.footer {
		text-align: center;
	}
	.footer a {
		display: inline-block;
		padding: 10px 6px;
		color: var(--planet-primary-text);
		font-weight: 600;
	}
	@media (max-width: 640px) {
		.card {
			padding: var(--space-md);
		}
	}
</style>
