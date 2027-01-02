<script lang="ts">
	import { onMount, tick, untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { errorText } from '$lib/api/client';
	import { createEvent, updateEvent } from '$lib/api/event';
	import { push } from '$lib/state/push.svelte';
	import type { CalendarEvent, EventScope, RepeatFreq, Visibility } from '$lib/types/event';
	import { addMonths, fromDateInput, toDateInput, WEEKDAYS } from '$lib/utils/date';
	import {
		ALL_DAY_REMINDERS,
		DEFAULT_REMINDER,
		TIMED_REMINDERS,
		isReminderPast
	} from '$lib/utils/reminder';
	import { toWebLink } from '$lib/utils/link';
	import { isAllDay, toScheduleRange } from '$lib/utils/schedule';
	import { VISIBILITY_OPTIONS } from '$lib/utils/visibility';
	import Icon from './Icon.svelte';
	import Modal from './Modal.svelte';

	let {
		date: initialDate,
		event,
		onClose,
		onSaved,
		onDelete
	}: {
		// 새 일정의 기본 날짜
		date: Date;
		// 있으면 수정, 없으면 등록
		event?: CalendarEvent;
		onClose: () => void;
		// many는 여러 날의 일정이 함께 바뀌었는지
		onSaved: (event: CalendarEvent, many: boolean) => void;
		onDelete: (event: CalendarEvent, scope: EventScope) => Promise<void>;
	} = $props();

	const hhmm = (iso: string) => new Date(iso).toTimeString().slice(0, 5);

	// 열릴 때의 값으로 한 번만 채운다.
	const original = untrack(() => event);
	const wasAllDay = original ? isAllDay(original.start_at, original.end_at) : true;

	let title = $state(original?.title ?? '');
	let place = $state(original?.place ?? '');
	let link = $state(original?.link ?? '');
	let description = $state(original?.description ?? '');
	// 빠르게 적는 일정이 많으므로, 적어 둔 내용이 없으면 접어 둔다.
	let showDetails = $state(!!(original?.place || original?.link || original?.description));
	let date = $state(
		toDateInput(original ? new Date(original.start_at) : untrack(() => initialDate))
	);
	let allDay = $state(wasAllDay);
	let start = $state(original && !wasAllDay ? hhmm(original.start_at) : '09:00');
	let end = $state(original && !wasAllDay ? hhmm(original.end_at) : '10:00');
	let visibility = $state<Visibility>(original?.visibility ?? 'private');
	let remindBefore = $state<number | null>(original?.remind_before ?? null);

	// 푸시를 받을 수 있는지에 따라 안내가 달라진다. 확인하지 못해도 등록에는 문제가 없다.
	onMount(() => {
		if (push.status === 'unknown') push.load().catch(() => {});
	});

	let placeInput = $state<HTMLInputElement>();
	async function openDetails() {
		showDetails = true;
		await tick();
		placeInput?.focus();
	}

	const range = $derived.by(() => {
		if (!date) return null;
		const [year, month, day] = date.split('-').map(Number);
		return toScheduleRange(year, month, day, allDay ? null : { start, end });
	});
	const remindPast = $derived(
		remindBefore !== null && range !== null && isReminderPast(range.start_at, remindBefore)
	);

	// 종일 일정과 시간이 있는 일정은 고를 수 있는 시각이 다르다.
	function handleAllDay() {
		remindBefore = allDay ? null : DEFAULT_REMINDER;
	}

	let enabling = $state(false);
	async function enablePush() {
		enabling = true;
		try {
			await push.enable();
		} catch (e) {
			error = errorText(e, '푸시 알림을 켜지 못했습니다. 알림 설정에서 다시 시도해 주세요.');
		} finally {
			enabling = false;
		}
	}

	const REPEATS: { value: RepeatFreq; label: string }[] = [
		{ value: 'daily', label: '매일' },
		{ value: 'weekly', label: '매주' },
		{ value: 'monthly', label: '매월' }
	];
	const DEFAULT_REPEAT_MONTHS = 3;
	const MAX_REPEAT_MONTHS = 12;

	// 직접 고르기 전에는 시작하는 날짜를 따라간다.
	let freq = $state<RepeatFreq | null>(null);
	let pickedDays = $state<number[] | null>(null);
	let pickedUntil = $state<string | null>(null);
	const weekdays = $derived(pickedDays ?? (date ? [fromDateInput(date).getDay()] : []));
	const until = $derived(
		pickedUntil ?? (date ? toDateInput(addMonths(fromDateInput(date), DEFAULT_REPEAT_MONTHS)) : '')
	);
	const maxUntil = $derived(
		date ? toDateInput(addMonths(fromDateInput(date), MAX_REPEAT_MONTHS)) : ''
	);

	function toggleDay(day: number) {
		pickedDays = weekdays.includes(day) ? weekdays.filter((d) => d !== day) : [...weekdays, day];
	}

	const detailPath = original ? resolve('/(app)/events/[id]', { id: original.id }) : '';
	const onDetail = page.url.pathname === detailPath;

	const isSeries = !!original?.series_id;
	let scope = $state<EventScope>('this');

	let busy = $state<'save' | 'delete' | null>(null);
	let error = $state('');

	const visibilityHelp = $derived(
		visibility === 'orbiters' && page.data.user?.orbit_approval === false
			? '공개 계정이라 누구나 나를 Orbit하면 볼 수 있습니다.'
			: VISIBILITY_OPTIONS.find((option) => option.value === visibility)?.help
	);

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (busy) return;
		if (!title.trim()) {
			error = '일정 이름을 입력해 주세요.';
			return;
		}
		if (!range) {
			error = '날짜를 선택해 주세요.';
			return;
		}
		if (!allDay && start >= end) {
			error = '종료 시간은 시작 시간보다 늦어야 합니다.';
			return;
		}
		if (freq === 'weekly' && weekdays.length === 0) {
			error = '반복할 요일을 골라 주세요.';
			return;
		}
		if (freq && !(until >= date && until <= maxUntil)) {
			error = '반복 종료일은 시작하는 날부터 1년 안에서 골라 주세요.';
			return;
		}

		const webLink = toWebLink(link);
		if (webLink === null) {
			error = '링크를 확인해 주세요. 예: https://example.com';
			return;
		}

		busy = 'save';
		error = '';
		try {
			const body = {
				title: title.trim(),
				description: description.trim(),
				place: place.trim(),
				link: webLink,
				...range,
				visibility,
				remind_before: remindBefore
			};
			if (original) {
				onSaved(await updateEvent(original.id, body, scope), scope === 'following');
			} else {
				const repeat = freq
					? { freq, until, weekdays: freq === 'weekly' ? weekdays : undefined }
					: undefined;
				onSaved(await createEvent({ ...body, repeat }), !!repeat);
			}
		} catch (e) {
			error = errorText(e, '저장하지 못했습니다. 잠시 후 다시 시도해 주세요.');
			busy = null;
		}
	}

	async function handleDelete() {
		if (busy || !original) return;
		const target = scope === 'following' ? '일정과 이후 반복 일정을 모두' : '일정을';
		if (!confirm(`'${original.title}' ${target} 삭제할까요?`)) return;
		busy = 'delete';
		error = '';
		try {
			await onDelete(original, scope);
		} catch (e) {
			error = errorText(e, '삭제하지 못했습니다. 잠시 후 다시 시도해 주세요.');
			busy = null;
		}
	}
</script>

<Modal title={original ? '일정 수정' : '일정 추가'} {onClose}>
	<form class="form" onsubmit={handleSubmit} oninput={() => (error = '')} novalidate>
		{#if original?.hidden}
			<p class="alert">
				운영자가 숨겨 나에게만 보이는 일정입니다.
				<a href={resolve('/(app)/events/[id]', { id: original.id })}>이유 보기</a>
			</p>
		{/if}

		{#if original?.canceled}
			<p class="alert">원래 일정이 취소됐습니다. 필요 없으면 아래에서 삭제해 주세요.</p>
		{:else if original?.copied_from_id}
			<p class="hint">
				다른 사람의 일정을 추가한 것입니다. 직접 고친 시간이나 장소는 원래 일정이 바뀌어도 그대로
				둡니다.
				<a class="source" href={resolve('/(app)/events/[id]', { id: original.copied_from_id })}
					>원래 일정 보기</a
				>
			</p>
		{/if}

		<label class="field">
			<span class="field-label">일정 이름</span>
			<input
				class="input"
				bind:value={title}
				data-autofocus={original ? undefined : ''}
				maxlength={100}
				placeholder="예: 저녁 약속"
				autocomplete="off"
			/>
		</label>

		<label class="field">
			<span class="field-label">날짜</span>
			<input class="input" type="date" bind:value={date} />
		</label>

		<div class="time">
			<label class="switch-row">
				<span class="field-label">하루 종일</span>
				<input
					class="switch"
					type="checkbox"
					role="switch"
					bind:checked={allDay}
					onchange={handleAllDay}
				/>
			</label>
			{#if !allDay}
				<div class="range">
					<label class="field">
						<span class="hint">시작</span>
						<input class="input" type="time" bind:value={start} />
					</label>
					<label class="field">
						<span class="hint">종료</span>
						<input class="input" type="time" bind:value={end} />
					</label>
				</div>
			{/if}
		</div>

		{#if showDetails}
			<label class="field">
				<span class="field-label">장소</span>
				<input
					class="input"
					bind:value={place}
					bind:this={placeInput}
					maxlength={100}
					placeholder="예: 강남역 11번 출구"
					autocomplete="off"
				/>
			</label>
			<label class="field">
				<span class="field-label">링크</span>
				<input
					class="input"
					type="url"
					bind:value={link}
					maxlength={500}
					placeholder="예매, 안내 페이지 주소"
					autocomplete="off"
				/>
			</label>
			<label class="field">
				<span class="field-label">메모</span>
				<textarea class="input" rows="3" maxlength={1000} bind:value={description}></textarea>
			</label>
			<p class="hint details">장소, 링크, 메모도 공개 범위에 맞춰 다른 사람에게 보입니다.</p>
		{:else}
			<button type="button" class="btn" onclick={openDetails}
				><Icon name="plus" size={18} />장소, 링크, 메모 추가</button
			>
		{/if}

		{#if !original}
			<div class="field">
				<label class="field">
					<span class="field-label">반복</span>
					<select class="input" bind:value={freq}>
						<option value={null}>반복 안 함</option>
						{#each REPEATS as option (option.value)}
							<option value={option.value}>{option.label}</option>
						{/each}
					</select>
				</label>
				{#if freq === 'weekly'}
					<div class="days" role="group" aria-label="반복할 요일">
						{#each WEEKDAYS as name, day (name)}
							<button
								type="button"
								aria-pressed={weekdays.includes(day)}
								aria-label="{name}요일"
								onclick={() => toggleDay(day)}>{name}</button
							>
						{/each}
					</div>
				{/if}
				{#if freq}
					<label class="field">
						<span class="hint">반복 종료일 (최대 1년)</span>
						<input
							class="input"
							type="date"
							min={date}
							max={maxUntil}
							bind:value={() => until, (value) => (pickedUntil = value)}
						/>
					</label>
				{/if}
				{#if freq === 'monthly' && date && fromDateInput(date).getDate() > 28}
					<p class="hint">그 날짜가 없는 달에는 말일에 등록합니다.</p>
				{/if}
			</div>
		{/if}

		<div class="field">
			<label class="field">
				<span class="field-label">알림</span>
				<select class="input" bind:value={remindBefore}>
					<option value={null}>없음</option>
					{#each allDay ? ALL_DAY_REMINDERS : TIMED_REMINDERS as option (option.value)}
						<option value={option.value}>{option.label}</option>
					{/each}
				</select>
			</label>
			{#if remindPast}
				<p class="hint">이미 지난 시각이라 알리지 않습니다.</p>
			{:else if remindBefore !== null && push.status === 'off'}
				<div class="push">
					<p class="hint">이 기기의 푸시 알림이 꺼져 있습니다.</p>
					<button type="button" class="btn" onclick={enablePush} disabled={enabling}>켜기</button>
				</div>
			{:else if remindBefore !== null && push.status !== 'on' && push.status !== 'unknown'}
				<p class="hint">이 기기에서는 앱 안의 알림 목록에 표시됩니다.</p>
			{/if}
		</div>

		<fieldset class="field">
			<legend class="field-label">공개 범위</legend>
			<div class="options">
				{#each VISIBILITY_OPTIONS as option (option.value)}
					<label>
						<input
							type="radio"
							name="visibility"
							value={option.value}
							bind:group={visibility}
							aria-describedby="visibility-help"
						/>
						<span><Icon name={option.icon} size={18} />{option.label}</span>
					</label>
				{/each}
			</div>
			<p id="visibility-help" class="hint">{visibilityHelp}</p>
		</fieldset>

		{#if isSeries}
			<fieldset class="field">
				<legend class="field-label">반복 일정의 수정 · 삭제 범위</legend>
				<div class="options two">
					<label>
						<input type="radio" name="scope" value="this" bind:group={scope} />
						<span>이 일정만</span>
					</label>
					<label>
						<input type="radio" name="scope" value="following" bind:group={scope} />
						<span>이후 모두</span>
					</label>
				</div>
			</fieldset>
		{/if}

		{#if error}<p class="alert" role="alert">{error}</p>{/if}

		<div class="actions">
			{#if original}
				<button type="button" class="btn danger" onclick={handleDelete} disabled={busy !== null}
					>삭제</button
				>
			{/if}
			<button class="btn primary block" disabled={busy !== null}>
				{#if busy === 'save'}<span class="spinner"></span>{/if}
				{original ? '저장' : '추가'}
			</button>
		</div>
		{#if original && !onDetail}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- resolve()로 만든 경로 -->
			<a class="btn ghost block" href={detailPath}
				><Icon name="share" size={18} />상세 보기 · 공유</a
			>
		{/if}
	</form>
</Modal>

<style>
	.source {
		color: var(--planet-primary-text);
		font-weight: 600;
		text-decoration: underline;
	}
	.details {
		margin-top: calc(var(--space-sm) * -1);
	}
	.alert a {
		flex-shrink: 0;
		font-weight: 600;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.range {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-sm);
		margin-top: var(--space-2xs);
	}
	.push {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-sm);
	}
	legend {
		margin-bottom: 6px;
	}
	.options {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-xs);
	}
	.options.two {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.days {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		gap: var(--space-2xs);
	}
	.days button {
		min-height: var(--tap);
		padding: 0;
		background: var(--surface);
		border: 1px solid var(--border-input);
		border-radius: var(--radius-md);
		color: var(--text-secondary);
		font-size: 0.875rem;
		font-weight: 600;
	}
	.days button[aria-pressed='true'] {
		background: rgba(var(--planet-primary-rgb), 0.14);
		border-color: var(--planet-primary-text);
		color: var(--text-primary);
	}
	.options label {
		position: relative;
	}
	.options input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		opacity: 0;
		cursor: pointer;
	}
	.options span {
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: var(--tap);
		border: 1px solid var(--border-input);
		border-radius: var(--radius-md);
		color: var(--text-secondary);
		font-size: 0.875rem;
		font-weight: 600;
	}
	.options:not(.two) span {
		flex-direction: column;
		gap: 4px;
		min-height: 64px;
	}
	.options input:checked + span {
		background: rgba(var(--planet-primary-rgb), 0.14);
		border-color: var(--planet-primary-text);
		color: var(--text-primary);
	}
	.options input:focus-visible + span {
		outline: 2px solid var(--planet-primary-text);
		outline-offset: 2px;
	}
	.actions {
		display: flex;
		align-items: center;
		gap: var(--space-xs);
	}
	.actions .block {
		flex: 1;
		width: auto;
	}
</style>
