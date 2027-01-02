<script lang="ts">
	import { shareLink } from '$lib/utils/share';
	import Icon from './Icon.svelte';

	let {
		title,
		url,
		label = '공유',
		block = true
	}: { title: string; url: string; label?: string; block?: boolean } = $props();

	let message = $state('');

	async function share() {
		message = await shareLink(title, url);
	}
</script>

<button type="button" class={['btn', { block }]} onclick={share}
	><Icon name="share" size={18} />{label}</button
>
<p class="hint" role="status">{message}</p>

<style>
	button {
		width: 100%;
	}
	p {
		overflow-wrap: anywhere;
		text-align: center;
	}
	p:empty {
		display: none;
	}
</style>
