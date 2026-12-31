<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	let {
		title,
		back,
		backLabel = '뒤로',
		heading = true,
		children
	}: {
		title: string;
		// 주소면 링크, 함수면 버튼이 된다.
		back?: string | (() => void);
		backLabel?: string;
		// 본문에 따로 h1이 있으면 false
		heading?: boolean;
		// 오른쪽에 놓을 버튼
		children?: Snippet;
	} = $props();
</script>

<div class={['page-head', { back }]}>
	<div class="title">
		{#if typeof back === 'string'}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- 부르는 쪽이 resolve()한 경로 -->
			<a href={back} class="icon-btn" aria-label={backLabel}><Icon name="left" /></a>
		{:else if back}
			<button class="icon-btn" onclick={back} aria-label={backLabel}><Icon name="left" /></button>
		{/if}
		{#if heading}
			<h1 class="page-title">{title}</h1>
		{:else}
			<p class="section-title">{title}</p>
		{/if}
	</div>
	{@render children?.()}
</div>

<style>
	.title {
		display: flex;
		align-items: center;
		gap: var(--space-2xs);
		min-width: 0;
	}
	.back .title {
		margin-left: calc(var(--space-sm) * -1);
	}
</style>
