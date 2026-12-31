<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { errorText } from '$lib/api/client';
	import { logout } from '$lib/api/auth';
	import { deleteAccount } from '$lib/api/user';
	import Modal from './Modal.svelte';

	let { username, onClose }: { username: string; onClose: () => void } = $props();

	let typed = $state('');
	let busy = $state(false);
	let error = $state('');

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (busy) return;
		if (typed.trim() !== username) {
			error = '아이디가 일치하지 않습니다.';
			return;
		}
		busy = true;
		error = '';
		try {
			await deleteAccount(username);
			await logout(); // 남은 쿠키를 지운다
			await goto(resolve('/'), { invalidateAll: true });
		} catch (e) {
			error = errorText(e, '계정을 삭제하지 못했습니다. 잠시 후 다시 시도해 주세요.');
			busy = false;
		}
	}
</script>

<Modal title="계정 삭제" {onClose}>
	<form class="form" onsubmit={handleSubmit} oninput={() => (error = '')} novalidate>
		<div>
			<p>아래 내용이 <b>바로 삭제되며 되돌릴 수 없습니다.</b></p>
			<ul>
				<li>프로필과 사진</li>
				<li>등록한 모든 일정</li>
				<li>Orbit 관계, 반응, 알림, 차단과 신고 기록</li>
			</ul>
			<p class="hint">
				카카오 · 네이버에 남은 Planet 연결은 각 서비스의 설정에서 끊을 수 있습니다.
			</p>
		</div>

		<label class="field">
			<span class="field-label">확인을 위해 아이디 <b>{username}</b>을(를) 입력해 주세요</span>
			<input
				class="input"
				bind:value={typed}
				autocomplete="off"
				autocapitalize="none"
				spellcheck="false"
			/>
		</label>

		{#if error}<p class="alert" role="alert">{error}</p>{/if}

		<button class="btn block delete" disabled={busy}>
			{#if busy}<span class="spinner"></span>{/if}
			계정 삭제
		</button>
	</form>
</Modal>

<style>
	ul {
		margin: var(--space-xs) 0;
		padding-left: var(--space-lg);
		list-style: disc;
	}
	.delete {
		background: var(--danger-text);
		border-color: var(--danger-text);
		color: var(--surface);
	}
	@media (hover: hover) {
		.delete:hover:not(:disabled) {
			background: var(--danger-text);
			border-color: var(--danger-text);
			color: var(--surface);
		}
	}
</style>
