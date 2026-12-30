<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';

	const notFound = $derived(page.status === 404);
</script>

<svelte:head><title>{notFound ? '찾을 수 없음' : '오류'} · Planet</title></svelte:head>

<main class="page narrow">
	<div class="empty">
		<h1 class="page-title">
			{notFound ? '페이지를 찾을 수 없습니다' : '문제가 발생했습니다'}
		</h1>
		<p>
			{notFound && page.error?.message === 'Not Found'
				? '주소가 바뀌었거나 삭제된 페이지입니다.'
				: page.error?.message}
		</p>
		{#if notFound}
			<a class="btn primary" href={resolve('/')}>홈으로</a>
		{:else}
			<button class="btn primary" onclick={() => location.reload()}>다시 시도</button>
		{/if}
	</div>
</main>
