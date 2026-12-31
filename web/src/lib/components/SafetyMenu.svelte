<script lang="ts">
	import { errorText } from '$lib/api/client';
	import { blockUser, type ReportTarget } from '$lib/api/safety';
	import { toast } from '$lib/state/toast.svelte';
	import Icon from './Icon.svelte';
	import ReportModal from './ReportModal.svelte';

	// 다른 사람의 프로필과 일정에 두는 신고 · 차단 메뉴
	let {
		user,
		target,
		blocked = false,
		onBlocked
	}: {
		user: { id: string; nickname: string };
		target: ReportTarget;
		blocked?: boolean;
		onBlocked: () => Promise<void>;
	} = $props();

	let root: HTMLDivElement;
	let trigger: HTMLButtonElement;
	let open = $state(false);
	let reporting = $state(false);
	let busy = $state(false);

	function closeOnOutside(e: Event) {
		if (open && !root.contains(e.target as Node)) open = false;
	}

	function handleKey(e: KeyboardEvent) {
		if (!open || e.key !== 'Escape') return;
		open = false;
		trigger.focus();
	}

	async function handleBlock() {
		open = false;
		const message =
			`${user.nickname}님을 차단할까요?\n\n` +
			'서로의 프로필 검색과 일정이 보이지 않고, Orbit도 해제됩니다. 상대에게는 알리지 않습니다.';
		if (!confirm(message)) return;
		busy = true;
		try {
			await blockUser(user.id);
			await onBlocked();
			toast.show(`${user.nickname}님을 차단했습니다.`);
		} catch (e) {
			alert(errorText(e, '차단하지 못했습니다. 잠시 후 다시 시도해 주세요.'));
		} finally {
			busy = false;
		}
	}

	async function handleReported(alsoBlocked: boolean) {
		reporting = false;
		if (alsoBlocked) await onBlocked();
		toast.show(alsoBlocked ? '신고하고 차단했습니다.' : '신고를 보냈습니다.');
	}
</script>

<svelte:window onclick={closeOnOutside} onfocusin={closeOnOutside} onkeydown={handleKey} />

<div class="menu" bind:this={root}>
	<button
		class="icon-btn"
		bind:this={trigger}
		aria-label="더보기"
		aria-expanded={open}
		disabled={busy}
		onclick={() => (open = !open)}><Icon name="more" /></button
	>
	{#if open}
		<div class="items">
			<button
				onclick={() => {
					open = false;
					reporting = true;
				}}
				><Icon name="flag" size={18} />{target.type === 'event'
					? '이 일정 신고'
					: '이 사용자 신고'}</button
			>
			{#if !blocked}
				<button class="danger" onclick={handleBlock}
					><Icon name="block" size={18} />{user.nickname}님 차단</button
				>
			{/if}
		</div>
	{/if}
</div>

{#if reporting}
	<ReportModal
		{target}
		{user}
		canBlock={!blocked}
		onClose={() => (reporting = false)}
		onDone={handleReported}
	/>
{/if}

<style>
	.menu {
		position: relative;
		flex-shrink: 0;
	}
	.items {
		display: flex;
		position: absolute;
		z-index: 10;
		top: calc(100% + 4px);
		right: 0;
		flex-direction: column;
		width: max-content;
		max-width: 260px;
		padding: var(--space-2xs);
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-md);
		box-shadow: var(--shadow-xl);
	}
	.items button {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
		min-height: 44px;
		padding: 0 var(--space-sm);
		background: transparent;
		border: none;
		border-radius: var(--radius-sm);
		overflow-wrap: anywhere;
		text-align: left;
	}
	.items .danger {
		color: var(--danger-text);
	}
	@media (hover: hover) {
		.items button:hover {
			background: var(--surface-hover);
		}
	}
</style>
