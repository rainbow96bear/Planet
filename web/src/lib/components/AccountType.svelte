<script lang="ts">
	import Icon, { type IconName } from './Icon.svelte';

	// API의 orbit_approval. true면 Orbit 요청을 직접 수락하는 비공개 계정이다.
	let { approval = $bindable() }: { approval: boolean } = $props();

	const TYPES: { approval: boolean; icon: IconName; label: string; help: string }[] = [
		{
			approval: false,
			icon: 'globe',
			label: '공개 계정',
			help: "누구나 바로 나를 Orbit하고 'Orbit 공개' 일정을 볼 수 있습니다."
		},
		{
			approval: true,
			icon: 'lock',
			label: '비공개 계정',
			help: "내가 수락한 사람만 나를 Orbit하고 'Orbit 공개' 일정을 볼 수 있습니다."
		}
	];
</script>

<fieldset>
	<legend class="field-label">계정 공개</legend>
	{#each TYPES as type (type.label)}
		<label>
			<input type="radio" name="account-type" value={type.approval} bind:group={approval} />
			<Icon name={type.icon} size={20} />
			<span><b>{type.label}</b><span class="hint">{type.help}</span></span>
		</label>
	{/each}
</fieldset>

<style>
	fieldset {
		display: flex;
		flex-direction: column;
		gap: var(--space-xs);
		min-width: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}
	legend {
		margin-bottom: var(--space-xs);
	}
	label {
		position: relative;
		display: flex;
		align-items: center;
		gap: var(--space-sm);
		padding: var(--space-sm);
		border: 1px solid var(--border-input);
		border-radius: var(--radius-md);
		color: var(--text-secondary);
		cursor: pointer;
	}
	label > span {
		flex: 1;
		min-width: 0;
	}
	b {
		display: block;
		color: var(--text-primary);
		font-size: 0.875rem;
		font-weight: 600;
	}
	input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		opacity: 0;
		cursor: pointer;
	}
	label:has(:checked) {
		background: rgba(var(--planet-primary-rgb), 0.14);
		border-color: var(--planet-primary-text);
		color: var(--planet-primary-text);
	}
	label:has(:focus-visible) {
		outline: 2px solid var(--planet-primary-text);
		outline-offset: 2px;
	}
</style>
