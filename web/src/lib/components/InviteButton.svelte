<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import ShareButton from './ShareButton.svelte';

	// 받은 사람이 이 링크로 가입하면 나를 바로 Orbit한다.
	const user = $derived(page.data.user);
</script>

{#if user}
	<ShareButton
		title="{user.nickname}님이 Planet에 초대했습니다"
		url={page.url.origin + resolve('/(auth)/invite/[username]', { username: user.username })}
		label="초대 링크"
		block={false}
	/>
{/if}
