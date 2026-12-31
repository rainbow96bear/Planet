<script lang="ts">
	import { resolve } from '$app/paths';

	let leaving = $state(false);
</script>

<!-- 뒤로 가기로 돌아왔을 때 버튼이 잠긴 채 남지 않게 한다. -->
<svelte:window onpageshow={() => (leaving = false)} />

<div class={['buttons', { leaving }]}>
	<a
		class="btn block kakao"
		data-sveltekit-reload
		href={resolve('/auth/[provider=provider]', { provider: 'kakao' })}
		onclick={() => (leaving = true)}>카카오로 시작하기</a
	>
	<a
		class="btn block naver"
		data-sveltekit-reload
		href={resolve('/auth/[provider=provider]', { provider: 'naver' })}
		onclick={() => (leaving = true)}>네이버로 시작하기</a
	>
</div>

<style>
	.buttons {
		display: flex;
		flex-direction: column;
		gap: var(--space-xs);
	}
	.leaving {
		opacity: 0.6;
		pointer-events: none;
	}
	/* 카카오 · 네이버 로그인 버튼 지정 색상 */
	.kakao {
		background: #fee500;
		border-color: #fee500;
		color: rgba(0, 0, 0, 0.85);
	}
	@media (hover: hover) {
		.kakao:hover:not(:disabled) {
			background: #fee500;
			border-color: #fee500;
			color: rgba(0, 0, 0, 0.85);
		}
	}
	.naver {
		background: #03c75a;
		border-color: #03c75a;
		color: #fff;
		font-weight: 700;
	}
	@media (hover: hover) {
		.naver:hover:not(:disabled) {
			background: #03c75a;
			border-color: #03c75a;
			color: #fff;
			font-weight: 700;
		}
	}
</style>
