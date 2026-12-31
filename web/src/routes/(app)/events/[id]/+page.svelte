<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { copyEvent, deleteEvent } from '$lib/api/event';
	import Avatar from '$lib/components/Avatar.svelte';
	import EventModal from '$lib/components/EventModal.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import ReactionButtons from '$lib/components/ReactionButtons.svelte';
	import ShareButton from '$lib/components/ShareButton.svelte';
	import { loginPath } from '$lib/utils/login';
	import { DEFAULT_REMINDER } from '$lib/utils/reminder';
	import { formatEventInKst, isAllDay } from '$lib/utils/schedule';
	import { visibilityLabel } from '$lib/utils/visibility';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	// 반응과 추가 여부는 응답을 기다리지 않고 화면에서 먼저 바꾼다.
	let event = $derived(data.event);
	const when = $derived(formatEventInKst(event.start_at, event.end_at));
	const url = $derived(page.url.origin + page.url.pathname);

	const SHARE_HELP = {
		private: "'나만 보기' 일정이라 링크를 받은 사람은 볼 수 없습니다.",
		orbiters: '내가 수락한 Orbit만 로그인한 뒤 볼 수 있습니다.',
		public: '링크를 받은 누구나 로그인하지 않고도 볼 수 있습니다.'
	};

	let editing = $state(false);
	let busy = $state(false);
	let error = $state('');

	async function handleCopy() {
		if (!page.data.user) {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- 로그인 경로에 쿼리만 덧붙임
			await goto(loginPath(page.url.pathname));
			return;
		}
		busy = true;
		error = '';
		try {
			await copyEvent(event.id, isAllDay(event.start_at, event.end_at) ? null : DEFAULT_REMINDER);
			event = { ...event, is_copied: true };
		} catch {
			error = '내 일정에 추가하지 못했습니다. 잠시 후 다시 시도해 주세요.';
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
	<meta property="og:description" content="{when} · {event.owner_nickname}님의 일정" />
	<!-- 개인의 일정이라 공개했더라도 검색 결과에는 나오지 않게 한다. -->
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="page narrow">
	<div class="page-head start">
		<button class="icon-btn" onclick={back} aria-label="뒤로"><Icon name="left" /></button>
		<p class="section-title">일정</p>
	</div>

	<article class="card">
		<div>
			<h1 class="page-title">{event.title}</h1>
			<p class="when"><Icon name="calendar" size={18} />{when}</p>
			{#if event.is_owner}
				<p class="hint">
					{visibilityLabel(event.visibility)}{event.series_id ? ' · 반복' : ''}{event.is_completed
						? ' · 완료'
						: ''}
				</p>
			{/if}
		</div>

		{#if event.description}<p class="description">{event.description}</p>{/if}

		<a class="person" href={resolve('/(app)/@[username]', { username: event.owner_username })}>
			<Avatar name={event.owner_nickname} src={event.owner_profile_image} size={36} />
			<span class="person-text">
				<span>{event.owner_nickname}</span>
				<span>@{event.owner_username}</span>
			</span>
		</a>

		<ReactionButtons
			eventId={event.id}
			reactions={event}
			onupdate={(patch) => (event = { ...event, ...patch })}
		/>
	</article>

	<div class="actions">
		{#if event.is_owner}
			<button class="btn primary block" onclick={() => (editing = true)}>수정</button>
		{:else if event.is_copied}
			<button class="btn block" disabled
				><Icon name="check" size={18} />내 일정에 추가했습니다</button
			>
		{:else}
			<button class="btn primary block" onclick={handleCopy} disabled={busy}>
				{#if busy}<span class="spinner"></span>{:else}<Icon name="plus" size={18} />{/if}
				{data.user ? '내 일정에 추가' : '로그인하고 내 일정에 추가'}
			</button>
			<p class="hint">나만 보이게 추가됩니다. 원래 일정이 바뀌어도 함께 바뀌지 않습니다.</p>
		{/if}
		{#if error}<p class="alert" role="alert">{error}</p>{/if}

		<ShareButton title={event.title} {url} />
		{#if event.is_owner}<p class="hint">{SHARE_HELP[event.visibility]}</p>{/if}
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
		}}
		onDelete={async (target, scope) => {
			await deleteEvent(target.id, scope);
			await goto(resolve('/'), { replaceState: true });
		}}
	/>
{/if}

<style>
	.start {
		justify-content: flex-start;
		gap: var(--space-2xs);
		margin-left: calc(var(--space-sm) * -1);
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
	.when {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
		margin: var(--space-xs) 0 var(--space-2xs);
		color: var(--planet-primary-text);
		font-weight: 600;
	}
	.description {
		white-space: pre-wrap;
	}
	.actions {
		display: flex;
		flex-direction: column;
		gap: var(--space-xs);
		margin-top: var(--space-md);
	}
	.actions .hint {
		margin-bottom: var(--space-xs);
		text-align: center;
	}
</style>
