<script lang="ts">
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import type { OrbitStatus, ProfileDetail } from '$lib/types/user';
	import Avatar from './Avatar.svelte';
	import InviteButton from './InviteButton.svelte';

	let {
		profile,
		orbitStatus,
		busy,
		onEnterOrbit,
		onLeaveOrbit,
		onUnblock,
		menu
	}: {
		profile: ProfileDetail;
		orbitStatus: OrbitStatus;
		busy: boolean;
		onEnterOrbit: () => void;
		onLeaveOrbit: () => void;
		onUnblock: () => void;
		// 버튼 옆에 놓을 메뉴
		menu?: Snippet;
	} = $props();

	// 버튼을 누르면 무엇이 달라지는지 미리 알려 준다.
	const relation = $derived.by(() => {
		if (profile.is_owner || profile.is_blocked) return '';
		if (orbitStatus === 'accepted') return '이 사람의 일정이 내 달력에 함께 표시됩니다.';
		if (orbitStatus === 'pending') return '요청을 보냈습니다. 수락되면 내 달력에 함께 표시됩니다.';
		return profile.orbit_approval
			? "요청이 수락되면 'Orbit 공개' 일정까지 내 달력에서 볼 수 있습니다."
			: "Orbit하면 'Orbit 공개' 일정까지 내 달력에서 볼 수 있습니다.";
	});
</script>

<header>
	<Avatar name={profile.nickname} src={profile.profile_image} size={64} />
	<div class="info">
		<h1 class="page-title">{profile.nickname}</h1>
		<p class="hint">@{profile.username}</p>
		<p class="stats">
			{#if profile.is_owner}
				<a href="{resolve('/orbiters')}?tab=orbiting" title="내가 Orbit한 사람"
					><b>{profile.orbit}</b> Orbit</a
				>
				<a href={resolve('/orbiters')} title="나를 Orbit한 사람"><b>{profile.gravity}</b> Gravity</a
				>
			{:else}
				<span title="{profile.nickname}님이 일정을 보는 사람 수"><b>{profile.orbit}</b> Orbit</span>
				<span title="{profile.nickname}님을 Orbit한 사람"><b>{profile.gravity}</b> Gravity</span>
			{/if}
		</p>
		{#if relation}<p class="hint relation">{relation}</p>{/if}
	</div>
	<div class="action">
		{#if profile.is_owner}
			<a href={resolve('/settings/profile')} class="btn">프로필 수정</a>
			<div class="invite"><InviteButton /></div>
		{:else if profile.is_blocked}
			<button class="btn" onclick={onUnblock} disabled={busy}>차단 해제</button>
		{:else if orbitStatus === 'accepted'}
			<button class="btn" onclick={onLeaveOrbit} disabled={busy}>Orbit 해제</button>
		{:else if orbitStatus === 'pending'}
			<button class="btn" onclick={onLeaveOrbit} disabled={busy}>요청 취소</button>
		{:else}
			<button class="btn primary" onclick={onEnterOrbit} disabled={busy}>
				{profile.orbit_approval ? 'Orbit 요청' : 'Orbit하기'}
			</button>
		{/if}
		{@render menu?.()}
	</div>
</header>

<style>
	header {
		display: flex;
		align-items: center;
		gap: var(--space-md);
		margin-bottom: var(--space-lg);
	}
	.info {
		flex: 1;
		min-width: 0;
	}
	.info h1,
	.info p:not(.relation) {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.action {
		display: flex;
		align-items: center;
		gap: var(--space-2xs);
	}
	.stats {
		display: flex;
		gap: var(--space-md);
		margin-top: 2px;
		font-size: 0.875rem;
	}
	@media (hover: hover) {
		a[title]:hover {
			text-decoration: underline;
		}
	}
	@media (max-width: 640px) {
		header {
			flex-wrap: wrap;
			gap: var(--space-sm);
			margin-bottom: var(--space-2xl);
		}
		.stats a {
			margin: -12px 0;
			padding: 12px 0;
		}
		.info {
			flex-basis: 60%;
		}
		.action {
			width: 100%;
		}
		.action .btn,
		.invite {
			flex: 1;
		}
	}
</style>
