<script lang="ts">
	import LegalLinks from '$lib/components/LegalLinks.svelte';
	import LegalText from '$lib/components/LegalText.svelte';
	import PageHead from '$lib/components/PageHead.svelte';
</script>

<svelte:head>
	<title>개인정보 처리방침 · Planet</title>
	<meta property="og:title" content="개인정보 처리방침 · Planet" />
	<meta property="og:description" content="Planet이 받는 정보와 쓰는 방법" />
</svelte:head>

<div class="page narrow">
	<PageHead title="개인정보 처리방침" />
	<LegalText doc="privacy" />
	<LegalLinks />
</div>
