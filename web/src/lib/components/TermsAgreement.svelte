<script lang="ts">
	import LegalText from './LegalText.svelte';

	let { agreeTerms = $bindable(false), agreePrivacy = $bindable(false) } = $props();

	let termsOpen = $state(false);
	let privacyOpen = $state(false);

	const allChecked = $derived(agreeTerms && agreePrivacy);

	function toggleAll(e: Event) {
		const checked = (e.target as HTMLInputElement).checked;
		agreeTerms = checked;
		agreePrivacy = checked;
	}
</script>

<div class="terms-wrapper">
	<label class="terms-all">
		<input type="checkbox" checked={allChecked} onchange={toggleAll} />
		<div class="terms-all-text">
			<span class="terms-all-label">전체 동의</span>
			<span class="terms-all-desc"
				>만 14세 이상이며, 이용약관과 개인정보 처리방침에 모두 동의합니다.</span
			>
		</div>
	</label>

	<div class="terms-divider"></div>

	<!-- 이용약관 -->
	<div class="terms-item">
		<div class="terms-item-row">
			<label class="terms-check">
				<input type="checkbox" bind:checked={agreeTerms} />
				<span>[필수] 이용약관 동의</span>
			</label>
			<button
				type="button"
				class={['terms-toggle', { open: termsOpen }]}
				onclick={() => (termsOpen = !termsOpen)}
				aria-expanded={termsOpen}
			>
				{termsOpen ? '접기' : '보기'}
			</button>
		</div>

		{#if termsOpen}
			<div class="terms-box" role="region" aria-label="이용약관 내용">
				<LegalText doc="terms" />
			</div>
		{/if}
	</div>

	<!-- 개인정보 처리방침 -->
	<div class="terms-item">
		<div class="terms-item-row">
			<label class="terms-check">
				<input type="checkbox" bind:checked={agreePrivacy} />
				<span>[필수] 개인정보 처리방침 동의</span>
			</label>
			<button
				type="button"
				class={['terms-toggle', { open: privacyOpen }]}
				onclick={() => (privacyOpen = !privacyOpen)}
				aria-expanded={privacyOpen}
			>
				{privacyOpen ? '접기' : '보기'}
			</button>
		</div>

		{#if privacyOpen}
			<div class="terms-box" role="region" aria-label="개인정보 처리방침 내용">
				<LegalText doc="privacy" />
			</div>
		{/if}
	</div>
</div>

<style>
	.terms-wrapper {
		margin: 0;
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		overflow: hidden;
	}

	/* ---------- 전체 동의 ---------- */

	.terms-all {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		padding: 0.9rem 1rem;
		background: rgba(var(--planet-primary-rgb), 0.05);
		border-bottom: 1px solid var(--border);
		cursor: pointer;
		user-select: none;
	}

	.terms-all input[type='checkbox'] {
		width: 17px;
		height: 17px;
		flex-shrink: 0;
		accent-color: var(--planet-primary);
		cursor: pointer;
	}

	.terms-all-text {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}

	.terms-all-label {
		font-size: 0.85rem;
		font-weight: 600;
		color: var(--text-primary);
	}

	.terms-all-desc {
		font-size: 0.75rem;
		color: var(--text-secondary);
	}

	.terms-divider {
		height: 1px;
		background: var(--border);
	}

	/* ---------- 개별 항목 ---------- */

	.terms-item {
		border-bottom: 1px solid var(--border);
	}

	.terms-item:last-child {
		border-bottom: none;
	}

	.terms-item-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-sm);
		padding: 0.85rem 1rem;
		background: var(--surface);
	}

	.terms-check {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		cursor: pointer;
		user-select: none;
		font-size: 0.82rem;
		color: var(--text-secondary);
	}

	.terms-check input[type='checkbox'] {
		width: 15px;
		height: 15px;
		flex-shrink: 0;
		accent-color: var(--planet-primary);
		cursor: pointer;
	}

	.terms-toggle {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		height: 28px;
		padding: 0 0.8rem;
		border: 1px solid var(--border);
		border-radius: var(--radius-md);
		background: var(--surface);
		color: var(--text-secondary);
		font-size: 0.75rem;
		font-weight: 600;
		cursor: pointer;
		white-space: nowrap;
		transition:
			background-color var(--transition-normal),
			border-color var(--transition-normal),
			color var(--transition-normal);
	}

	@media (hover: hover) {
		.terms-toggle:hover {
			border-color: var(--planet-primary);
			color: var(--planet-primary);
		}
	}

	.terms-toggle.open {
		background: var(--planet-primary);
		border-color: var(--planet-primary);
		color: var(--text-on-primary);
	}

	/* ---------- 약관 ---------- */

	.terms-box {
		margin: 0 1rem var(--space-md);
		padding: var(--space-md);
		background: var(--bg);
		border: 1px solid var(--border);
		border-radius: var(--radius-md);
		max-height: 240px;
		overflow-y: auto;

		font-size: 0.8rem;
		line-height: 1.75;
		color: var(--text-secondary);

		scrollbar-width: thin;
		scrollbar-color: var(--border) transparent;
	}

	.terms-box::-webkit-scrollbar {
		width: 6px;
	}

	.terms-box::-webkit-scrollbar-thumb {
		background: var(--border);
		border-radius: 999px;
	}

	/* ---------- Mobile ---------- */

	@media (max-width: 520px) {
		.terms-item-row {
			padding: 0.8rem;
		}

		.terms-box {
			margin: 0 0.8rem 0.8rem;
			padding: 0.9rem;
			max-height: 220px;
		}

		.terms-toggle {
			padding: 0 0.7rem;
			font-size: 0.72rem;
		}
	}

	/* 글자까지 포함한 줄 전체를 누를 수 있게 한다. */
	.terms-check {
		flex: 1;
		min-height: var(--tap);
	}
	.terms-toggle {
		min-width: var(--tap);
		min-height: 36px;
	}
</style>
