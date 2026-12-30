<script lang="ts">
	import { resolve } from '$app/paths';
	import { install } from '$lib/state/install.svelte';
	import Icon from './Icon.svelte';
	import Modal from './Modal.svelte';

	// onClose를 주면 닫기 버튼이 생긴다.
	let { onClose }: { onClose?: () => void } = $props();

	let guide = $state(false);
	const way = $derived(install.way);

	function openBrowser() {
		const url = new URL(resolve('/'), location.origin).href;
		location.href = `kakaotalk://web/openExternal?url=${encodeURIComponent(url)}`;
	}
</script>

{#if way}
	<section class="card install" aria-label="홈 화면에 추가">
		<img src="/icons/icon-192.png" alt="" width="44" height="44" />
		<div class="text">
			<b>앱처럼 사용하기</b>
			<p class="hint">홈 화면에서 바로 엽니다.</p>
		</div>
		<button
			type="button"
			class="btn primary"
			onclick={() => (way === 'prompt' ? install.showPrompt() : (guide = true))}>추가</button
		>
		{#if onClose}
			<button type="button" class="icon-btn" aria-label="다시 보지 않기" onclick={onClose}
				><Icon name="close" /></button
			>
		{/if}
	</section>
{/if}

{#if guide}
	<Modal title="홈 화면에 추가" onClose={() => (guide = false)}>
		{#if way === 'kakaotalk' || way === 'inapp'}
			<p>
				지금은 다른 앱 안에서 열려 있어 추가할 수 없습니다. Safari나 Chrome에서 Planet을 열어
				주세요.
			</p>
			{#if way === 'kakaotalk'}
				<button class="btn primary block open" onclick={openBrowser}>브라우저에서 열기</button>
			{/if}
		{:else}
			<ol>
				{#if way === 'ios'}
					<li>
						브라우저의 <b>공유</b> 버튼
						<span class="share"><Icon name="share" size={18} /></span>을 누릅니다.
						<p class="hint">보이지 않으면 <b>⋯</b> 메뉴 안에 있습니다.</p>
					</li>
					<li>아래로 내려 <b>홈 화면에 추가</b>를 누릅니다.</li>
					<li>오른쪽 위의 <b>추가</b>를 누릅니다.</li>
				{:else}
					<li>브라우저의 <b>메뉴</b>를 엽니다.</li>
					<li><b>홈 화면에 추가</b> 또는 <b>앱 설치</b>를 누릅니다.</li>
				{/if}
			</ol>
			<p class="hint">추가한 뒤 처음 열 때 한 번 더 로그인해야 할 수 있습니다.</p>
		{/if}
	</Modal>
{/if}

<style>
	.install {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		padding: var(--space-sm) var(--space-md);
	}
	img {
		border: 1px solid var(--border);
		border-radius: var(--radius-md);
	}
	.text {
		flex: 1;
		min-width: 0;
	}
	.icon-btn {
		margin: 0 calc(var(--space-xs) * -1);
	}
	@media (max-width: 360px) {
		img {
			display: none;
		}
	}
	.open {
		margin-top: var(--space-lg);
	}
	ol {
		display: flex;
		flex-direction: column;
		gap: var(--space-sm);
		margin: 0 0 var(--space-md);
		padding-left: var(--space-lg);
	}
	.share {
		display: inline-flex;
		vertical-align: -3px;
		color: var(--planet-primary-text);
	}
</style>
