<script lang="ts">
	import { resolve } from '$app/paths';
	import Avatar from './Avatar.svelte';

	let {
		username,
		nickname,
		image,
		size = 40
	}: { username: string; nickname: string; image?: string | null; size?: number } = $props();
</script>

<a class="person" href={resolve('/(app)/@[username]', { username })}>
	<Avatar name={nickname} src={image} {size} />
	<span class="person-text"><span>{nickname}</span><span>@{username}</span></span>
</a>
