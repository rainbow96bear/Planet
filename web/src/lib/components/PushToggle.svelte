<script lang="ts">
	import { errorText } from '$lib/api/client';
	import { push } from '$lib/state/push.svelte';
	import InstallCard from './InstallCard.svelte';

	let busy = $state(false);
	let error = $state('');

	async function handleChange(e: Event & { currentTarget: HTMLInputElement }) {
		const input = e.currentTarget;
		busy = true;
		error = '';
		try {
			await (input.checked ? push.enable() : push.disable());
		} catch (e) {
			error = errorText(e, '알림 설정을 바꾸지 못했습니다. 잠시 후 다시 시도해 주세요.');
		} finally {
			busy = false;
			input.checked = push.status === 'on'; // 권한을 거절했으면 다시 꺼진 상태로
		}
	}
</script>

{#if push.status === 'unavailable'}
	<p class="hint">아직 푸시 알림을 지원하지 않습니다. 알림은 앱 안의 목록에서 볼 수 있습니다.</p>
{:else if push.status === 'unsupported'}
	<p class="hint">
		이 브라우저에서는 푸시 알림을 받을 수 없습니다. iPhone과 iPad는 홈 화면에 추가한 Planet에서 켤
		수 있습니다.
	</p>
	<div class="install"><InstallCard /></div>
{:else}
	<label class="switch-row">
		<span class="field-label">이 기기에서 푸시 알림 받기</span>
		<input
			class="switch"
			type="checkbox"
			role="switch"
			checked={push.status === 'on'}
			disabled={busy || push.status === 'denied'}
			onchange={handleChange}
		/>
	</label>
	{#if push.status === 'denied'}
		<p class="hint">
			알림이 차단되어 있습니다. 브라우저나 휴대폰 설정에서 Planet의 알림을 허용한 뒤 다시 열어
			주세요.
		</p>
	{/if}
	{#if error}<p class="alert" role="alert">{error}</p>{/if}
{/if}

<style>
	.install {
		margin-top: var(--space-sm);
	}
	.switch:disabled {
		opacity: 0.5;
	}
</style>
