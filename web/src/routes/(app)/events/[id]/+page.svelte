<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { errorText } from '$lib/api/client';
	import { copyEvent, deleteEvent, removeCopy } from '$lib/api/event';
	import ContactLine from '$lib/components/ContactLine.svelte';
	import GoingList from '$lib/components/GoingList.svelte';
	import EventModal from '$lib/components/EventModal.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import PageHead from '$lib/components/PageHead.svelte';
	import PersonLink from '$lib/components/PersonLink.svelte';
	import ReactionButtons from '$lib/components/ReactionButtons.svelte';
	import SafetyMenu from '$lib/components/SafetyMenu.svelte';
	import ShareButton from '$lib/components/ShareButton.svelte';
	import { toneOf } from '$lib/state/tones';
	import { toast } from '$lib/state/toast.svelte';
	import { mapLink, siteOf } from '$lib/utils/link';
	import { loginPath } from '$lib/utils/login';
	import { DEFAULT_REMINDER } from '$lib/utils/reminder';
	import { formatEventInKst, isAllDay } from '$lib/utils/schedule';
	import { visibilityLabel } from '$lib/utils/visibility';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	// 반응과 추가 여부는 응답을 기다리지 않고 화면에서 먼저 바꾼다.
	let event = $derived(data.event);
	const when = $derived(formatEventInKst(event.start_at, event.end_at));
	const ended = $derived(new Date(event.end_at) < new Date());
	const tone = $derived(toneOf(event.owner_nickname));
	const url = $derived(page.url.origin + page.url.pathname);

	const SHARE_HELP = {
		private: "'나만 보기' 일정이라 링크를 받은 사람은 볼 수 없습니다.",
		orbiters: '나를 Orbit한 사람만 로그인한 뒤 볼 수 있습니다.',
		public: '링크를 받은 누구나 로그인하지 않고도 볼 수 있습니다.'
	};

	let editing = $state(false);
	let busy = $state(false);
	let error = $state('');

	async function handleCopy(going: boolean) {
		if (!page.data.user) {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- 로그인 경로에 쿼리만 덧붙임
			await goto(loginPath(page.url.pathname));
			return;
		}
		const remindBefore = isAllDay(event.start_at, event.end_at) ? null : DEFAULT_REMINDER;
		const added = event.is_copied;
		await change(
			() => copyEvent(event.id, going, remindBefore),
			going ? '간다고 표시했습니다.' : added ? '이제 나만 봅니다.' : '내 일정에 추가했습니다.'
		);
	}

	const handleRemove = () => change(() => removeCopy(event.id), '내 일정에서 뺐습니다.');

	// 가는 사람과 인원이 함께 바뀌므로 다시 불러온다.
	async function change(action: () => Promise<unknown>, done: string) {
		busy = true;
		error = '';
		try {
			await action();
			await invalidateAll();
			toast.show(done);
		} catch (e) {
			error = errorText(e, '처리하지 못했습니다. 잠시 후 다시 시도해 주세요.');
		} finally {
			busy = false;
		}
	}

	function back() {
		// 링크로 바로 들어왔으면 돌아갈 화면이 없다.
		if (history.length > 1) history.back();
		else goto(resolve('/'));
	}
</script>

<svelte:head>
	<title>{event.title} · Planet</title>
	<meta property="og:title" content={event.title} />
	<meta
		property="og:description"
		content={[when, event.place, `${event.owner_nickname}님의 일정`].filter(Boolean).join(' · ')}
	/>
	<!-- 개인의 일정이라 공개했더라도 검색 결과에는 나오지 않게 한다. -->
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="page medium">
	<PageHead title="일정" {back} heading={false}>
		{#if data.user && !event.is_owner}
			<SafetyMenu
				user={{ id: event.owner_id, nickname: event.owner_nickname }}
				target={{ type: 'event', id: event.id }}
				onBlocked={() => goto(resolve('/'), { replaceState: true, invalidateAll: true })}
			/>
		{/if}
	</PageHead>

	{#if event.hidden}
		<div class="alert hidden" role="status">
			<p><b>운영자가 숨긴 일정입니다.</b> 나에게만 보이고, 지워지지는 않습니다.</p>
			{#if event.hidden_reason}<p>이유: {event.hidden_reason}</p>{/if}
			<ContactLine email={data.operator.email} subject="Planet 숨긴 일정 문의 ({event.id})" />
		</div>
	{/if}

	<div class="columns">
		<article class="card">
			<div class="summary tone-{tone}">
				<h1 class="page-title">{event.title}</h1>
				<p class="when"><Icon name="calendar" size={18} />{when}</p>
				{#if event.place}
					<p class="info">
						<Icon name="pin" size={18} /><span>{event.place}</span>
						<a href={mapLink(event.place)} target="_blank" rel="external noopener noreferrer"
							>지도</a
						>
					</p>
				{/if}
				{#if event.link}
					<p class="info">
						<Icon name="link" size={18} />
						<a href={event.link} target="_blank" rel="external noopener noreferrer nofollow ugc"
							>{siteOf(event.link)}</a
						>
					</p>
				{/if}
				{#if event.is_owner}
					<p class="hint">
						{visibilityLabel(event.visibility)}{event.series_id ? ' · 반복' : ''}{event.is_completed
							? ' · 완료'
							: ''}
					</p>
				{/if}
			</div>

			{#if event.description}<p class="description">{event.description}</p>{/if}

			<PersonLink
				username={event.owner_username}
				nickname={event.owner_nickname}
				image={event.owner_profile_image}
				size={36}
			/>

			<GoingList {event} />

			<ReactionButtons
				eventId={event.id}
				reactions={event}
				onupdate={(patch) => (event = { ...event, ...patch })}
			/>
		</article>

		<div class="actions">
			{#if event.is_owner}
				<button class="btn primary block" onclick={() => (editing = true)}>수정</button>
			{:else}
				{#if event.is_copied}
					<p class="added">
						<Icon name="check" size={18} />{event.is_going
							? '갑니다 · 내 일정에 있습니다'
							: '내 일정에 나만 보기로 있습니다'}
					</p>
				{/if}
				{#if !event.is_going && !ended}
					<button class="btn primary block" onclick={() => handleCopy(true)} disabled={busy}>
						{#if busy}<span class="spinner"></span>{/if}
						{data.user ? '나도 갈래요' : '로그인하고 나도 갈래요'}
					</button>
					<p class="hint">올린 사람과 나를 Orbit한 사람에게 내가 간다고 보입니다.</p>
				{/if}
				{#if data.user && (event.is_going || !event.is_copied)}
					<button class="btn block" onclick={() => handleCopy(false)} disabled={busy}
						><Icon name="lock" size={18} />{event.is_going
							? '나만 보기로 바꾸기'
							: '나만 보기로 추가'}</button
					>
				{/if}
				{#if event.is_copied}
					<button class="btn ghost" onclick={handleRemove} disabled={busy}>내 일정에서 빼기</button>
				{:else}
					<p class="hint">시간이나 장소가 바뀌거나 취소되면 내 일정에도 반영하고 알려 드립니다.</p>
				{/if}
			{/if}
			{#if error}<p class="alert" role="alert">{error}</p>{/if}

			{#if !event.hidden}
				<ShareButton title={event.title} {url} />
				{#if event.is_owner}<p class="hint">{SHARE_HELP[event.visibility]}</p>{/if}
			{/if}
		</div>
	</div>
</div>

{#if editing}
	<EventModal
		date={new Date(event.start_at)}
		{event}
		onClose={() => (editing = false)}
		onSaved={async () => {
			editing = false;
			await invalidateAll();
			toast.show('일정을 수정했습니다.');
		}}
		onDelete={async (target, scope) => {
			await deleteEvent(target.id, scope);
			await goto(resolve('/'), { replaceState: true });
			toast.show('일정을 삭제했습니다.');
		}}
	/>
{/if}

<style>
	.hidden {
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-2xs);
		margin-bottom: var(--space-md);
		overflow-wrap: anywhere;
	}
	.columns {
		display: grid;
		grid-template-columns: minmax(0, 1fr) var(--aside);
		align-items: start;
		gap: var(--space-xl);
	}
	@media (max-width: 800px) {
		.columns {
			grid-template-columns: minmax(0, 1fr);
			gap: var(--space-md);
		}
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-md);
		padding: var(--space-lg);
	}
	h1,
	.description {
		overflow-wrap: anywhere;
	}
	/* 달력에서 본 것과 같은 사람의 색 */
	.summary {
		padding-left: var(--space-md);
		border-left: 4px solid var(--tone-dot);
	}
	.when {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
		margin: var(--space-xs) 0 var(--space-2xs);
		color: var(--text-primary);
		font-weight: 600;
	}
	.info {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
		color: var(--text-primary);
	}
	.info span {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.info a {
		padding: var(--space-xs) 0;
		color: var(--planet-primary-text);
		font-weight: 600;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.description {
		white-space: pre-wrap;
	}
	.actions {
		display: flex;
		flex-direction: column;
		gap: var(--space-xs);
	}
	.added {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2xs);
		color: var(--planet-primary-text);
		font-weight: 600;
	}
	.actions .hint {
		margin-bottom: var(--space-xs);
		text-align: center;
	}
</style>
