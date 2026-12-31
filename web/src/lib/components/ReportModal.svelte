<script lang="ts">
	import { errorText } from '$lib/api/client';
	import { blockUser, sendReport, type ReportReason, type ReportTarget } from '$lib/api/safety';
	import Modal from './Modal.svelte';

	let {
		target,
		user,
		canBlock,
		onClose,
		onDone
	}: {
		target: ReportTarget;
		user: { id: string; nickname: string };
		canBlock: boolean;
		onClose: () => void;
		onDone: (blocked: boolean) => void;
	} = $props();

	const REASONS: { value: ReportReason; label: string }[] = [
		{ value: 'spam', label: '스팸 · 광고' },
		{ value: 'abuse', label: '욕설 · 괴롭힘' },
		{ value: 'sexual', label: '음란 · 선정적인 내용' },
		{ value: 'impersonation', label: '다른 사람 사칭' },
		{ value: 'privacy', label: '개인정보 노출' },
		{ value: 'other', label: '기타' }
	];
	const MAX_DETAIL = 500;

	let reason = $state<ReportReason>();
	let detail = $state('');
	let block = $state(false);
	let busy = $state(false);
	let error = $state('');

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (busy) return;
		if (!reason) {
			error = '신고하는 이유를 골라 주세요.';
			return;
		}
		if (reason === 'other' && !detail.trim()) {
			error = '어떤 문제인지 적어 주세요.';
			return;
		}
		busy = true;
		error = '';
		try {
			await sendReport(target, reason, detail);
			if (block) await blockUser(user.id);
			onDone(block);
		} catch (e) {
			error = errorText(e, '신고를 보내지 못했습니다. 잠시 후 다시 시도해 주세요.');
			busy = false;
		}
	}
</script>

<Modal title={target.type === 'event' ? '일정 신고' : `${user.nickname}님 신고`} {onClose}>
	<form class="form" onsubmit={handleSubmit} oninput={() => (error = '')} novalidate>
		<fieldset class="field">
			<legend class="field-label">어떤 문제가 있나요?</legend>
			{#each REASONS as option (option.value)}
				<label class="choice">
					<input type="radio" name="reason" value={option.value} bind:group={reason} />
					{option.label}
				</label>
			{/each}
		</fieldset>

		<label class="field">
			<span class="field-label">자세한 내용{reason === 'other' ? '' : ' (선택)'}</span>
			<textarea class="input" rows="3" maxlength={MAX_DETAIL} bind:value={detail}></textarea>
		</label>

		{#if canBlock}
			<label class="choice">
				<input type="checkbox" bind:checked={block} />
				{user.nickname}님을 차단하기
			</label>
		{/if}

		<p class="hint">신고한 사실은 상대에게 알리지 않습니다.</p>
		{#if error}<p class="alert" role="alert">{error}</p>{/if}

		<button class="btn primary block" disabled={busy}>
			{#if busy}<span class="spinner"></span>{/if}
			신고하기
		</button>
	</form>
</Modal>

<style>
	fieldset {
		gap: 0;
		min-width: 0;
		padding: 0;
		border: none;
	}
	legend {
		margin-bottom: var(--space-2xs);
	}
	.choice {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		min-height: 40px;
		cursor: pointer;
	}
	.choice input {
		width: 18px;
		height: 18px;
		accent-color: var(--planet-primary-strong);
	}
	textarea {
		height: auto;
		min-height: 88px;
		padding: var(--space-sm);
		resize: vertical;
	}
	@media (max-width: 640px) {
		.choice {
			min-height: var(--tap);
		}
	}
</style>
