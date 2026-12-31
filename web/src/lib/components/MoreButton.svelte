<script lang="ts">
	// 목록 끝에 두는 '더 보기'. 실패하면 같은 자리에서 다시 누를 수 있다.
	let { onLoad }: { onLoad: () => Promise<void> } = $props();

	let busy = $state(false);
	let failed = $state(false);

	async function handleClick() {
		busy = true;
		failed = false;
		try {
			await onLoad();
		} catch {
			failed = true;
		} finally {
			busy = false;
		}
	}
</script>

<div>
	{#if failed}<p class="hint" role="alert">불러오지 못했습니다.</p>{/if}
	<button class="btn" onclick={handleClick} disabled={busy}>
		{#if busy}<span class="spinner"></span>{/if}
		{failed ? '다시 시도' : '더 보기'}
	</button>
</div>

<style>
	div {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-xs);
		padding: var(--space-md);
	}
	.btn {
		min-width: 120px;
	}
</style>
