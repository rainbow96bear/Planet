<script lang="ts">
	import { resolve } from '$app/paths';
	import { WEEKDAYS } from '$lib/utils/date';
	import { personTone } from '$lib/utils/personTone';
	import Icon, { type IconName } from './Icon.svelte';
	import LoginButtons from './LoginButtons.svelte';

	const FEATURES: { icon: IconName; title: string; text: string }[] = [
		{
			icon: 'calendar',
			title: '한 달력에서 함께 보기',
			text: '관심 있는 사람을 Orbit하면 그 사람의 일정이 내 달력에 겹쳐 보입니다.'
		},
		{
			icon: 'lock',
			title: '일정마다 공개 범위 정하기',
			text: '나만 보기, Orbit 공개, 전체 공개 중에 고릅니다.'
		},
		{
			icon: 'people',
			title: '볼 사람은 내가 결정',
			text: '비공개 계정으로 바꾸면 내가 수락한 사람만 나를 Orbit할 수 있습니다.'
		}
	];
	// 실제 달력과 같은 모양의 한 주. day는 요일(0은 일요일)이다.
	const WEEK: { day: number; date: number; items: { title: string; who?: string }[] }[] = [
		{ day: 1, date: 4, items: [{ title: '팀 회의' }, { title: '풋살', who: '민수' }] },
		{ day: 2, date: 5, items: [{ title: '치과' }] },
		{ day: 3, date: 6, items: [{ title: '전시회 관람', who: '지윤' }] },
		{ day: 4, date: 7, items: [] },
		{ day: 5, date: 8, items: [{ title: '저녁 약속' }, { title: '재즈 공연', who: '민수' }] }
	];
	const PEOPLE = ['민수', '지윤'];
</script>

<div class="page landing">
	<section class="hero">
		<div>
			<h1>친구의 시간과<br />내 시간을 한곳에서</h1>
			<p class="lead">일정을 기록하고, 보여주고 싶은 사람에게만 공유하세요.</p>
			<div class="login"><LoginButtons /></div>
			<a class="btn ghost" href={resolve('/explore')}>먼저 둘러보기</a>
		</div>
		<figure class="card" aria-label="내 일정과 두 친구의 일정이 함께 보이는 한 주 달력 예시">
			<div class="week">
				{#each WEEK as d (d.date)}
					<div class="day">
						<span class="date">{WEEKDAYS[d.day]}<b>{d.date}</b></span>
						{#each d.items as item (item.title)}
							<span class="item tone-{item.who ? personTone(item.who) : 'self'}">{item.title}</span>
						{/each}
					</div>
				{/each}
			</div>
			<figcaption>
				<span class="tone-self"><i></i>나</span>
				{#each PEOPLE as name (name)}
					<span class="tone-{personTone(name)}"><i></i>{name}</span>
				{/each}
			</figcaption>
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
	.landing {
		max-width: 1160px;
	}
	.hero {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 560px);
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
	.week {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		min-height: 168px;
	}
	.day {
		display: flex;
		flex-direction: column;
		gap: var(--space-2xs);
		padding: 0 var(--space-2xs);
	}
	.day + .day {
		border-left: 1px solid var(--border-subtle);
	}
	.date {
		display: flex;
		flex-direction: column;
		align-items: center;
		margin-bottom: var(--space-2xs);
		color: var(--text-secondary);
		font-size: 0.75rem;
	}
	.date b {
		color: var(--text-primary);
		font-size: 1.0625rem;
	}
	.item {
		padding: 3px 6px;
		background: var(--tone-bg);
		border-left: 3px solid var(--tone-dot);
		border-radius: 4px;
		color: var(--tone-text);
		font-size: 0.75rem;
		font-weight: 600;
		line-height: 1.35;
	}
	figcaption {
		display: flex;
		gap: var(--space-md);
		padding-top: var(--space-sm);
		border-top: 1px solid var(--border-subtle);
		color: var(--text-secondary);
		font-size: 0.8125rem;
	}
	figcaption span {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	figcaption i {
		width: 8px;
		height: 8px;
		background: var(--tone-dot);
		border-radius: 50%;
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
