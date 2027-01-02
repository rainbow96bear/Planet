<script lang="ts">
	import { resolve } from '$app/paths';
	import Icon from './Icon.svelte';
	import InviteButton from './InviteButton.svelte';

	let { added, onAdd, onClose }: { added: boolean; onAdd: () => void; onClose: () => void } =
		$props();
</script>

<section class="card" aria-labelledby="start-title">
	<header>
		<div>
			<h2 id="start-title" class="section-title">Planet 시작하기</h2>
			<p class="hint">내 시간을 기록하고, 관심 있는 사람의 시간을 함께 볼 수 있습니다.</p>
		</div>
		<button class="icon-btn" aria-label="시작 안내 닫기" onclick={onClose}
			><Icon name="close" /></button
		>
	</header>
	<ol>
		<li>
			<span class="icon"><Icon name={added ? 'check' : 'calendar'} /></span>
			<div>
				<b>첫 일정 추가</b>
				<p class="hint">
					{added ? '추가했습니다.' : '처음에는 나만 볼 수 있게 저장됩니다.'}
				</p>
			</div>
			<button class={['btn', { primary: !added }]} onclick={onAdd}>
				{added ? '더 추가' : '일정 추가'}
			</button>
		</li>
		<li>
			<span class="icon"><Icon name="people" /></span>
			<div>
				<b>사람 찾아 Orbit하기</b>
				<p class="hint">Orbit하면 그 사람의 일정이 내 달력에 겹쳐 보입니다.</p>
			</div>
			<a class="btn" href={resolve('/search')}>사람 찾기</a>
		</li>
		<li>
			<span class="icon"><Icon name="share" /></span>
			<div>
				<b>친구 초대하기</b>
				<p class="hint">친구가 링크로 가입하면 나와 바로 이어집니다.</p>
			</div>
			<div class="invite"><InviteButton /></div>
		</li>
		<li>
			<span class="icon"><Icon name="globe" /></span>
			<div>
				<b>공개된 일정 둘러보기</b>
				<p class="hint">다른 사람들이 공유한 일정을 구경해 보세요.</p>
			</div>
			<a class="btn" href="{resolve('/explore')}?tab=all">둘러보기</a>
		</li>
	</ol>
</section>

<style>
	header {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
	}
	header .icon-btn {
		margin: calc(var(--space-xs) * -1) calc(var(--space-xs) * -1) 0 0;
	}
	ol {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-lg);
		margin: var(--space-md) 0 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		align-content: start;
		gap: var(--space-xs) var(--space-sm);
	}
	li > .btn,
	.invite {
		grid-column: 2;
		justify-self: start;
	}
	.icon {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 36px;
		height: 36px;
		background: var(--tone-self-bg);
		border-radius: 50%;
		color: var(--tone-self-text);
	}
	@media (max-width: 900px) {
		ol {
			grid-template-columns: minmax(0, 1fr);
			gap: var(--space-md);
		}
		li {
			grid-template-columns: auto minmax(0, 1fr) auto;
			align-items: center;
		}
		li > .btn,
		.invite {
			grid-column: 3;
		}
	}
</style>
