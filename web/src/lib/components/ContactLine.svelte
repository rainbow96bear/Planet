<script lang="ts">
	// 운영자의 조치에 이의가 있을 때 연락할 곳
	let { email, subject }: { email: string; subject: string } = $props();
</script>

{#if email}
	<p>
		잘못된 조치라고 생각하면
		<a href="mailto:{email}?subject={encodeURIComponent(subject)}">{email}</a>로 알려 주세요.
	</p>
{/if}

<style>
	a {
		font-weight: 600;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	p {
		overflow-wrap: anywhere;
	}
</style>
