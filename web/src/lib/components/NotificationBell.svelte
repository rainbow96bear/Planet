<script lang="ts">
	import { resolve } from '$app/paths';
	import { unread } from '$lib/state/unread.svelte';
	import Icon from './Icon.svelte';
	import NotificationList from './NotificationList.svelte';

	let open = $state(false);
	let root: HTMLDivElement;
</script>

<svelte:window
	onclick={(e) => {
		if (open && !root.contains(e.target as Node)) open = false;
	}}
	onkeydown={(e) => {
		if (e.key === 'Escape') open = false;
	}}
/>

<div class="bell" bind:this={root}>
	<button
		class="icon-btn"
		onclick={() => (open = !open)}
		aria-expanded={open}
		aria-label="알림 {unread.count}개"
	>
		<Icon name="bell" />
		{#if unread.count > 0}
			<span class="badge">{unread.count > 99 ? '99+' : unread.count}</span>
		{/if}
	</button>
	{#if open}
		<div class="panel" role="dialog" aria-label="알림">
			<NotificationList onNavigate={() => (open = false)} />
			<a
				class="btn ghost settings"
				href={resolve('/settings/notifications')}
				onclick={() => (open = false)}><Icon name="settings" size={18} />알림 설정</a
			>
		</div>
	{/if}
</div>

<style>
	.bell {
		position: relative;
	}
	.badge {
		position: absolute;
		top: 2px;
		right: 0;
	}
	.settings {
		width: 100%;
		min-height: 48px;
		border-top-color: var(--border-subtle);
		border-radius: 0;
	}
	.panel {
		position: absolute;
		top: calc(100% + var(--space-xs));
		right: 0;
		z-index: var(--z-dropdown);
		width: 380px;
		max-height: min(560px, calc(100dvh - 100px));
		overflow-y: auto;
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		box-shadow: var(--shadow-lg);
	}
</style>
