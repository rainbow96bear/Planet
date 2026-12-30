<script lang="ts">
	import { resolve } from '$app/paths';
	import Icon from '$lib/components/Icon.svelte';
	import NotificationList from '$lib/components/NotificationList.svelte';
</script>

<svelte:head><title>알림 · Planet</title></svelte:head>

<div class="page narrow">
	<div class="page-head">
		<h1 class="page-title">알림</h1>
		<a class="icon-btn" href={resolve('/settings/notifications')} aria-label="알림 설정"
			><Icon name="settings" /></a
		>
	</div>
	<div class="list"><NotificationList /></div>
</div>
