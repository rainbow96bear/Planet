<script lang="ts">
	import LoginButtons from '$lib/components/LoginButtons.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();
</script>

<svelte:head><title>로그인 · Planet</title></svelte:head>

<div class="card">
	<h1 class="page-title">로그인</h1>
	<p class="hint">일정을 기록하고, 보여주고 싶은 사람에게만 공유하세요.</p>

	{#if data.joined}
		<p class="alert success" role="status">가입을 마쳤습니다. 한 번 더 로그인해 주세요.</p>
	{:else if data.failed}
		<p class="alert" role="alert">로그인하지 못했습니다. 다시 시도해 주세요.</p>
	{/if}

	<LoginButtons />
	<p class="hint">처음이라면 로그인한 뒤 프로필을 만듭니다.</p>
</div>

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-md);
		padding: var(--space-xl);
	}
	.page-title + .hint {
		margin-top: calc(var(--space-sm) * -1);
	}
</style>
