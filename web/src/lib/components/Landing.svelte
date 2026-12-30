<script lang="ts">
	import { resolve } from '$app/paths';
	import Avatar from './Avatar.svelte';
	import Icon, { type IconName } from './Icon.svelte';
	import LoginButtons from './LoginButtons.svelte';

	const FEATURES: { icon: IconName; title: string; text: string }[] = [
		{
			icon: 'calendar',
			title: '한 달력에서 함께 보기',
			text: '내 일정과 관심 있는 사람의 일정을 겹쳐 봅니다.'
		},
		{
			icon: 'lock',
			title: '일정마다 공개 범위 정하기',
			text: '나만 보기, Orbit 공개, 전체 공개 중에 고릅니다.'
		},
		{
			icon: 'people',
			title: '볼 사람은 내가 결정',
			text: '내가 수락한 사람만 내 일정을 볼 수 있습니다.'
		}
	];
	const SAMPLE = [
		{ time: '10:00', title: '팀 회의', who: '나' },
		{ time: '13:00', title: '전시회 관람', who: '지윤' },
		{ time: '19:00', title: '재즈 공연 보기', who: '민수' }
	];
</script>

<div class="page">
	<section class="hero">
		<div>
			<h1>친구의 시간과<br />내 시간을 한곳에서</h1>
			<p class="lead">일정을 기록하고, 보여주고 싶은 사람에게만 공유하세요.</p>
			<div class="login"><LoginButtons /></div>
			<a class="btn ghost" href={resolve('/explore')}>먼저 둘러보기</a>
		</div>
		<figure class="card" aria-label="화면 예시">
			<figcaption class="hint">예시 · 오늘의 일정</figcaption>
			<ul>
				{#each SAMPLE as s (s.title)}
					<li>
						<span class="time">{s.time}</span>
						<span class="title">{s.title}</span>
						<Avatar name={s.who} size={28} />
					</li>
				{/each}
			</ul>
		</figure>
	</section>

	<ul class="features">
		{#each FEATURES as f (f.title)}
			<li>
				<Icon name={f.icon} size={24} />
				<div>
					<h2>{f.title}</h2>
					<p class="hint">{f.text}</p>
				</div>
			</li>
		{/each}
	</ul>
</div>

<style>
	.hero {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 420px);
		align-items: center;
		gap: var(--space-4xl);
		padding: var(--space-4xl) 0;
	}
	h1 {
		font-size: 2.5rem;
		font-weight: 700;
		letter-spacing: -0.03em;
		line-height: 1.25;
	}
	.lead {
		margin: var(--space-md) 0 var(--space-xl);
		color: var(--text-secondary);
		font-size: 1.0625rem;
	}
	.login {
		max-width: 340px;
		margin-bottom: var(--space-xs);
	}
	figure {
		margin: 0;
	}
	figure li {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		padding: var(--space-sm) 0;
	}
	figure li + li {
		border-top: 1px solid var(--border-subtle);
	}
	.time {
		color: var(--text-secondary);
		font-variant-numeric: tabular-nums;
	}
	.title {
		flex: 1;
		font-weight: 600;
	}
	.features {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-xl);
		padding-top: var(--space-xl);
		border-top: 1px solid var(--border);
	}
	.features li {
		display: flex;
		gap: var(--space-sm);
	}
	.features :global(svg) {
		flex-shrink: 0;
		color: var(--planet-primary-text);
	}
	h2 {
		font-size: 1rem;
		font-weight: 700;
	}
	@media (max-width: 800px) {
		.hero {
			grid-template-columns: minmax(0, 1fr);
			gap: var(--space-xl);
			padding: var(--space-xl) 0;
		}
		h1 {
			font-size: 1.875rem;
		}
		.login {
			max-width: none;
		}
		.features {
			grid-template-columns: minmax(0, 1fr);
			gap: var(--space-lg);
		}
	}
	@media (max-width: 640px) {
		.hero .ghost {
			width: 100%;
		}
	}
</style>
