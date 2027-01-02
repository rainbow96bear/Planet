<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { errorText, faultRef } from '$lib/api/client';
	import { updatePushSettings } from '$lib/api/notification';
	import AccountPage from '$lib/components/AccountPage.svelte';
	import ErrorNumber from '$lib/components/ErrorNumber.svelte';
	import PushToggle from '$lib/components/PushToggle.svelte';
	import { push } from '$lib/state/push.svelte';
	import type { ErrorRef } from '$lib/utils/errorRef';
	import type { PushSettings } from '$lib/types/notification';

	const TYPES: { key: keyof PushSettings; label: string; help: string }[] = [
		{
			key: 'reminder',
			label: '일정 알림',
			help: '정한 시각에, 그리고 추가한 일정이 바뀌거나 취소되면 알립니다.'
		},
		{ key: 'orbit', label: 'Orbit', help: '새 Orbit과 요청, 수락을 알립니다.' },
		{ key: 'reaction', label: '반응과 참여', help: '내 일정에 반응하거나 간다고 했을 때 알립니다.' }
	];

	let settings = $state<PushSettings | null>(null);
	let failed = $state(false);
	let failedRef = $state<ErrorRef>();
	let error = $state('');

	async function load() {
		failed = false;
		try {
			settings = await push.load();
		} catch (e) {
			failed = true;
			failedRef = faultRef(e);
		}
	}
	onMount(load);

	async function toggle(key: keyof PushSettings) {
		if (!settings) return;
		const next = !settings[key];
		settings[key] = next;
		error = '';
		try {
			await updatePushSettings({ [key]: next });
		} catch (e) {
			settings[key] = !next;
			error = errorText(e, '저장하지 못했습니다. 잠시 후 다시 시도해 주세요.');
		}
	}
</script>

<svelte:head><title>알림 설정 · Planet</title></svelte:head>

<AccountPage title="알림 설정" back={resolve('/notifications')} backLabel="알림으로 돌아가기">
	{#if failed}
		<div class="empty">
			<strong>설정을 불러오지 못했습니다</strong>
			<ErrorNumber of={failedRef} />
			<button class="btn" onclick={load}>다시 시도</button>
		</div>
	{:else if !settings}
		<div class="empty" role="status"><span class="spinner"></span>불러오는 중</div>
	{:else}
		<section class="card"><PushToggle /></section>

		{#if push.status !== 'unavailable'}
			<section>
				<h2 class="section-title">푸시로 받을 알림</h2>
				<p class="hint">모든 기기에 적용됩니다. 꺼도 알림 목록에는 남습니다.</p>
				<ul class="list">
					{#each TYPES as type (type.key)}
						<li>
							<label class="switch-row">
								<span>
									<span class="field-label">{type.label}</span>
									<span class="hint">{type.help}</span>
								</span>
								<input
									class="switch"
									type="checkbox"
									role="switch"
									aria-label={type.label}
									checked={settings[type.key]}
									onchange={() => toggle(type.key)}
								/>
							</label>
						</li>
					{/each}
				</ul>
				{#if error}<p class="alert" role="alert">{error}</p>{/if}
			</section>
		{/if}
	{/if}
</AccountPage>

<style>
	section + section {
		margin-top: var(--space-xl);
	}
	.card {
		padding: var(--space-sm) var(--space-md);
	}
	.list {
		margin: var(--space-sm) 0;
	}
	.list .switch-row {
		padding: var(--space-sm) var(--space-md);
	}
	.list .hint {
		display: block;
	}
</style>
