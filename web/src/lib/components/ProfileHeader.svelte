<script lang="ts">
	import { resolve } from '$app/paths';
	import type { OrbitStatus, ProfileDetail } from '$lib/types/user';
	import Avatar from './Avatar.svelte';

	let {
		profile,
		orbitStatus,
		busy,
		onEnterOrbit,
		onLeaveOrbit
	}: {
		profile: ProfileDetail;
		orbitStatus: OrbitStatus;
		busy: boolean;
		onEnterOrbit: () => void;
		onLeaveOrbit: () => void;
	} = $props();
</script>

<header>
	<Avatar name={profile.nickname} src={profile.profile_image} size={64} />
	<div class="info">
		<h1 class="page-title">{profile.nickname}</h1>
		<p class="hint">@{profile.username}</p>
		<p class="stats">
			<span title="{profile.nickname}님이 보는 사람"><b>{profile.orbit}</b> Orbit</span>
			{#if profile.is_owner}
				<a href={resolve('/orbiters')} title="나를 Orbit한 사람"><b>{profile.gravity}</b> Gravity</a
				>
			{:else}
				<span title="{profile.nickname}님을 Orbit한 사람"><b>{profile.gravity}</b> Gravity</span>
			{/if}
		</p>
	</div>
	<div class="action">
		{#if profile.is_owner}
			<a href={resolve('/settings/profile')} class="btn">프로필 수정</a>
		{:else if orbitStatus === 'accepted'}
			<button class="btn" onclick={onLeaveOrbit} disabled={busy}>Orbit 해제</button>
		{:else if orbitStatus === 'pending'}
			<button class="btn" onclick={onLeaveOrbit} disabled={busy}>요청 취소</button>
		{:else}
			<button class="btn primary" onclick={onEnterOrbit} disabled={busy}>
				{profile.orbit_approval ? 'Orbit 요청' : 'Orbit하기'}
			</button>
		{/if}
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
	.info p {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.stats {
		display: flex;
		gap: var(--space-md);
		margin-top: 2px;
		font-size: 0.875rem;
	}
	a[title]:hover {
		text-decoration: underline;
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
		.action,
		.action .btn {
			width: 100%;
		}
	}
</style>
