<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import ErrorNumber from './ErrorNumber.svelte';
	import { isReturnable, loginPath } from '$lib/utils/login';

	const notFound = $derived(page.status === 404);
</script>

<svelte:head><title>{notFound ? '찾을 수 없음' : '오류'} · Planet</title></svelte:head>

<div class="page narrow">
	<div class="empty">
		<h1 class="page-title">
			{!notFound
				? '문제가 발생했습니다'
				: isReturnable(page.url.pathname)
					? '일정을 볼 수 없습니다'
					: '페이지를 찾을 수 없습니다'}
		</h1>
		<p>
			{notFound && page.error?.message === 'Not Found'
				? '주소가 바뀌었거나 삭제된 페이지입니다.'
				: page.error?.message}
		</p>
		<ErrorNumber of={page.error?.ref} />
		{#if notFound && !page.data.user && isReturnable(page.url.pathname)}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()로 만든 경로 -->
			<a class="btn primary" href={loginPath(page.url.pathname)}>로그인</a>
		{:else if notFound}
			<a class="btn primary" href={resolve('/')}>홈으로</a>
		{:else}
			<button class="btn primary" onclick={() => location.reload()}>다시 시도</button>
		{/if}
	</div>
</div>
