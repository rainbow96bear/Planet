<script lang="ts">
	import ContactLine from '$lib/components/ContactLine.svelte';
	import ErrorNumber from '$lib/components/ErrorNumber.svelte';
	import LegalLinks from '$lib/components/LegalLinks.svelte';
	import LoginButtons from '$lib/components/LoginButtons.svelte';
	import TestAccounts from '$lib/components/TestAccounts.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();
</script>

<svelte:head><title>로그인 · Planet</title></svelte:head>

<div class="card">
	<h1 class="page-title">로그인</h1>
	<p class="hint">일정을 기록하고, 보여주고 싶은 사람에게만 공유하세요.</p>

	{#if data.disabled}
		<div class="alert disabled" role="alert">
			<p><b>이용이 정지된 계정입니다.</b></p>
			{#if data.disabled.reason}<p>이유: {data.disabled.reason}</p>{/if}
			<p>정지된 동안 다른 사람에게 일정이 보이지 않습니다. 일정은 지워지지 않습니다.</p>
			<ContactLine email={data.operator.email} subject="Planet 계정 정지 문의" />
		</div>
	{:else if data.error === 'state'}
		<p class="alert" role="alert">
			로그인을 시작한 화면으로 돌아오지 않았습니다. 여기서 다시 로그인하거나, 홈 화면의 Planet을
			다시 열어 주세요.
		</p>
	{:else if data.error}
		<div class="alert" role="alert">
			<div>
				<p>로그인하지 못했습니다. 다시 시도해 주세요.</p>
				<ErrorNumber of={data.ref} />
			</div>
		</div>
	{/if}

	<LoginButtons />
	<p class="hint">처음이라면 로그인한 뒤 프로필을 만듭니다.</p>
	{#if data.testAccounts.length}<TestAccounts accounts={data.testAccounts} />{/if}
</div>

<LegalLinks />

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-md);
		padding: var(--space-xl);
	}
	.disabled {
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-2xs);
		overflow-wrap: anywhere;
	}
	.page-title + .hint {
		margin-top: calc(var(--space-sm) * -1);
	}
</style>
