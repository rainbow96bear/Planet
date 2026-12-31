<script lang="ts">
	import { page } from '$app/state';
	import { personTone } from '$lib/utils/personTone';

	let {
		name,
		src,
		size = 40,
		me = name === page.data.user?.nickname
	}: { name: string; src?: string | null; size?: number; me?: boolean } = $props();

	// 이미지를 불러오지 못하면 이름 첫 글자로 바꾼다.
	let failedSrc = $state<string | null>(null);
</script>

{#if src && src !== failedSrc}
	<img
		{src}
		alt=""
		class="avatar"
		style:width="{size}px"
		style:height="{size}px"
		onerror={() => (failedSrc = src)}
	/>
{:else}
	<span
		class="avatar tone-{me ? 'self' : personTone(name)}"
		style:width="{size}px"
		style:height="{size}px"
		style:font-size="{size * 0.42}px"
		aria-hidden="true">{name.charAt(0)}</span
	>
{/if}

<style>
	.avatar {
		display: inline-flex;
		flex-shrink: 0;
		align-items: center;
		justify-content: center;
		background: var(--tone-bg, var(--surface-alt));
		border-radius: 50%;
		color: var(--tone-text);
		font-weight: 700;
		object-fit: cover;
	}
</style>
