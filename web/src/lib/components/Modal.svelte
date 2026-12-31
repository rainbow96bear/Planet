<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	let { title, onClose, children }: { title: string; onClose: () => void; children: Snippet } =
		$props();

	// <dialog>를 쓰면 포커스 가두기와 Esc 닫기를 브라우저가 처리한다.
	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}
</script>

<dialog
	{@attach open}
	aria-label={title}
	oncancel={(e) => {
		e.preventDefault();
		onClose();
	}}
	onclick={(e) => e.target === e.currentTarget && onClose()}
>
	<div class="body">
		<header>
			<h2>{title}</h2>
			<button class="icon-btn" onclick={onClose} aria-label="닫기"><Icon name="close" /></button>
		</header>
		{@render children()}
	</div>
</dialog>

<style>
	dialog {
		width: calc(100% - var(--space-2xl));
		max-width: 440px;
		max-height: calc(100dvh - var(--space-3xl));
		padding: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		background: var(--surface);
		border: none;
		border-radius: var(--radius-lg);
		color: inherit;
		box-shadow: var(--shadow-xl);
	}
	dialog::backdrop {
		background: rgba(34, 58, 94, 0.4);
	}
	.body {
		padding: var(--space-md) var(--space-xl) var(--space-xl);
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin: 0 calc(var(--space-xs) * -1) var(--space-sm) 0;
	}
	h2 {
		font-size: 1.125rem;
		font-weight: 700;
	}
	/* 휴대폰에서는 엄지가 닿는 아래쪽에서 올라온다. */
	@media (max-width: 640px) {
		dialog {
			width: 100%;
			max-width: none;
			max-height: 92dvh;
			margin: auto 0 0;
			border-radius: var(--radius-xl) var(--radius-xl) 0 0;
		}
		.body {
			padding: var(--space-sm) var(--space-md) calc(var(--space-md) + env(safe-area-inset-bottom));
		}
	}
</style>
