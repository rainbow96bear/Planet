<script lang="ts">
	import { resolve } from '$app/paths';
	import Icon from '$lib/components/Icon.svelte';
	import PageHead from '$lib/components/PageHead.svelte';
	import NotificationList from '$lib/components/NotificationList.svelte';
</script>

<svelte:head><title>알림 · Planet</title></svelte:head>

<div class="page narrow">
	<PageHead title="알림">
		<a class="icon-btn" href={resolve('/settings/notifications')} aria-label="알림 설정"
			><Icon name="settings" /></a
		>
	</PageHead>
	<div class="list"><NotificationList /></div>
</div>
