<script lang="ts">
	import Avatar from '$lib/components/Avatar.svelte';
	import LegalLinks from '$lib/components/LegalLinks.svelte';
	import LoginButtons from '$lib/components/LoginButtons.svelte';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const inviter = $derived(data.inviter);
	const title = $derived(`${inviter.nickname}님이 Planet에 초대했습니다`);
	const promise = $derived(
		inviter.orbit_approval
			? `가입하면 ${inviter.nickname}님에게 Orbit을 요청합니다. 수락되면 일정이 내 달력에 함께 보입니다.`
			: `가입하면 ${inviter.nickname}님을 Orbit해, 공유한 일정이 내 달력에 함께 보입니다.`
	);
</script>

<svelte:head>
	<title>{title}</title>
	<meta property="og:title" content={title} />
	<meta
		property="og:description"
		content="{inviter.nickname}님의 일정을 내 달력에서 함께 볼 수 있습니다."
	/>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="card">
	<Avatar name={inviter.nickname} src={inviter.profile_image} size={72} />
	<h1 class="page-title">{title}</h1>
	<p>{promise}</p>
	<div class="login"><LoginButtons /></div>
	<p class="hint">내 일정은 내가 공개한 것만 다른 사람에게 보입니다.</p>
</div>

<LegalLinks />

<style>
	.card {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-md);
		padding: var(--space-xl);
		text-align: center;
		overflow-wrap: anywhere;
		word-break: keep-all;
	}
	p:not(.hint) {
		color: var(--text-secondary);
	}
	.login {
		width: 100%;
	}
</style>
