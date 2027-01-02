<script lang="ts">
	import type { TestAccount } from '$lib/types/auth';
	import Avatar from './Avatar.svelte';

	// 로컬에서 API의 TEST_DATA를 켰을 때만 보인다.
	let { accounts }: { accounts: TestAccount[] } = $props();
</script>

<section>
	<h2 class="field-label">테스트 계정으로 시작</h2>
	<p class="hint">내 PC에서만 보입니다. 누르면 바로 로그인됩니다.</p>
	<form method="POST" action="?/test">
		{#each accounts as account (account.username)}
			<button name="username" value={account.username}>
				<Avatar name={account.nickname} size={36} />
				<span><b>{account.nickname}</b><span class="hint">{account.note}</span></span>
			</button>
		{/each}
	</form>
</section>

<style>
	section {
		padding-top: var(--space-md);
		border-top: 1px solid var(--border);
	}
	form {
		display: flex;
		flex-direction: column;
		margin: var(--space-xs) calc(var(--space-xs) * -1) 0;
	}
	button {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		min-height: var(--tap);
		padding: var(--space-xs);
		background: none;
		border: 0;
		border-radius: var(--radius-md);
		text-align: left;
		cursor: pointer;
	}
	button > span:last-child {
		flex: 1;
		min-width: 0;
	}
	b {
		display: block;
		color: var(--text-primary);
		font-size: 0.875rem;
		font-weight: 600;
	}
	@media (hover: hover) {
		button:hover {
			background: rgba(var(--planet-primary-rgb), 0.1);
		}
	}
</style>
