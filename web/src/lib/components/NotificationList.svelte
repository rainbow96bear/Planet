<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { errorText, faultRef } from '$lib/api/client';
	import { getNotifications, markAllRead } from '$lib/api/notification';
	import { mayHaveMore } from '$lib/api/page';
	import { refreshUnread, unread } from '$lib/state/unread.svelte';
	import type { Notification } from '$lib/types/notification';
	import { timeAgo, toDateInput } from '$lib/utils/date';
	import type { ErrorRef } from '$lib/utils/errorRef';
	import { formatEventWhen } from '$lib/utils/reminder';
	import { formatTimeRange } from '$lib/utils/schedule';
	import Avatar from './Avatar.svelte';
	import ErrorNumber from './ErrorNumber.svelte';
	import Icon from './Icon.svelte';
	import MoreButton from './MoreButton.svelte';

	let { onNavigate }: { onNavigate?: () => void } = $props();

	const FILTERS = [
		{ value: 'all', label: '전체' },
		{ value: 'reminder', label: '일정' },
		{ value: 'orbit', label: 'Orbit' },
		{ value: 'reaction', label: '반응' }
	] as const;

	const MESSAGE: Record<
		Exclude<
			Notification['type'],
			'event_reminder' | 'event_hidden' | 'event_changed' | 'event_canceled'
		>,
		string
	> = {
		orbit_entered: '님이 나를 Orbit했습니다',
		orbit_requested: '님이 Orbit을 요청했습니다',
		orbit_accepted: '님이 Orbit 요청을 수락했습니다',
		event_going: '님이 내 일정에 간다고 했습니다',
		reaction: '님이 내 일정에 반응했습니다',
		comment: '님이 내 일정에 댓글을 남겼습니다'
	};

	const NOTICE = {
		event_reminder: '',
		event_changed: ' 일정이 바뀌었습니다',
		event_canceled: ' 일정이 취소됐습니다'
	};

	let notifications = $state<Notification[]>([]);
	let hasMore = $state(false);
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let failedRef = $state<ErrorRef>();
	let filter = $state<(typeof FILTERS)[number]['value']>('all');
	let actionError = $state('');

	const filtered = $derived(
		notifications.filter((n) => filter === 'all' || category(n.type) === filter)
	);

	function category(type: Notification['type']) {
		if (type.startsWith('event_') && type !== 'event_going') return 'reminder';
		return type.startsWith('orbit_') ? 'orbit' : 'reaction';
	}

	async function load() {
		status = 'loading';
		try {
			notifications = await getNotifications();
			hasMore = mayHaveMore(notifications);
			status = 'ready';
			refreshUnread();
		} catch (e) {
			status = 'error';
			failedRef = faultRef(e);
		}
	}
	onMount(load);

	async function loadMore() {
		const older = await getNotifications(notifications[notifications.length - 1]);
		notifications = [...notifications, ...older];
		hasMore = mayHaveMore(older);
	}

	async function handleMarkAll() {
		const previous = notifications;
		const previousCount = unread.count;
		actionError = '';
		notifications = notifications.map((n) => ({ ...n, is_read: true }));
		unread.count = 0;
		try {
			await markAllRead();
		} catch (e) {
			notifications = previous;
			unread.count = previousCount;
			actionError = errorText(e, '읽음으로 바꾸지 못했습니다.');
		}
	}
</script>

<div class="toolbar">
	<div class="segmented" role="group" aria-label="알림 종류">
		{#each FILTERS as f (f.value)}
			<button aria-pressed={filter === f.value} onclick={() => (filter = f.value)}>{f.label}</button
			>
		{/each}
	</div>
	<button class="btn ghost" onclick={handleMarkAll} disabled={unread.count === 0}>모두 읽음</button>
</div>

{#if actionError}<p class="alert" role="alert">{actionError}</p>{/if}

{#if status === 'loading'}
	<div class="empty" role="status"><span class="spinner"></span>불러오는 중</div>
{:else if status === 'error'}
	<div class="empty">
		<strong>알림을 불러오지 못했습니다</strong>
		<ErrorNumber of={failedRef} />
		<button class="btn" onclick={load}>다시 시도</button>
	</div>
{:else if filtered.length === 0}
	<div class="empty">
		<strong>{hasMore ? '최근 알림에는 없습니다' : '알림이 없습니다'}</strong>
		{#if !hasMore}
			<span class="hint">일정 알림이나 Orbit 요청, 반응이 오면 여기에 표시됩니다.</span>
		{/if}
	</div>
{:else}
	<ul class="items">
		{#each filtered as n (n.id)}
			<li>
				<!-- eslint-disable svelte/no-navigation-without-resolve -- resolve()한 경로에 쿼리만 덧붙임 -->
				<a
					class={['item', { unread: !n.is_read }]}
					href={n.event_start_at
						? `${resolve('/')}?date=${toDateInput(new Date(n.event_start_at))}`
						: n.type === 'orbit_requested'
							? resolve('/orbiters')
							: n.event_id
								? resolve('/(app)/events/[id]', { id: n.event_id })
								: resolve('/(app)/@[username]', { username: n.actor_username })}
					onclick={onNavigate}
				>
					{#if (n.type === 'event_reminder' || n.type === 'event_changed' || n.type === 'event_canceled') && n.event_start_at && n.event_end_at}
						<span class="calendar"
							><Icon name={n.type === 'event_canceled' ? 'close' : 'calendar'} /></span
						>
						<span class="text">
							<span><b>{n.event_title}</b>{NOTICE[n.type]}</span>
							<span class="hint">
								{formatEventWhen(
									n.event_start_at,
									formatTimeRange(n.event_start_at, n.event_end_at)
								)} · {timeAgo(n.created_at)}
							</span>
						</span>
					{:else if n.type === 'event_hidden'}
						<span class="calendar"><Icon name="block" /></span>
						<span class="text">
							<b>{n.event_title}</b>
							<span class="hint">운영자가 숨긴 일정입니다. 이유 보기 · {timeAgo(n.created_at)}</span
							>
						</span>
					{:else if n.type !== 'event_reminder' && n.type !== 'event_changed' && n.type !== 'event_canceled'}
						<Avatar name={n.actor_nickname} src={n.actor_profile_image} />
						<span class="text">
							<span><b>{n.actor_nickname}</b>{MESSAGE[n.type]}</span>
							<span class="hint"
								>{n.event_title ? `${n.event_title} · ` : ''}{timeAgo(n.created_at)}</span
							>
						</span>
					{/if}
					{#if !n.is_read}<span class="dot"><span class="sr-only">안 읽음</span></span>{/if}
				</a>
				<!-- eslint-enable svelte/no-navigation-without-resolve -->
			</li>
		{/each}
	</ul>
{/if}
{#if status === 'ready' && hasMore}<MoreButton onLoad={loadMore} />{/if}

<style>
	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-xs);
		padding: var(--space-xs) var(--space-xs) var(--space-xs) var(--space-sm);
	}
	.toolbar .btn {
		margin-left: auto;
	}
	.calendar {
		display: flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		width: 40px;
		height: 40px;
		background: rgba(var(--planet-primary-rgb), 0.14);
		border-radius: 50%;
		color: var(--planet-primary-text);
	}
	.item {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		padding: var(--space-sm) var(--space-md);
		border-top: 1px solid var(--border-subtle);
	}
	@media (hover: hover) {
		.item:hover {
			background: var(--surface-hover);
		}
	}
	.item.unread {
		background: rgba(var(--planet-primary-rgb), 0.07);
	}
	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.dot {
		flex-shrink: 0;
		width: 8px;
		height: 8px;
		background: var(--planet-primary);
		border-radius: 50%;
	}
</style>
