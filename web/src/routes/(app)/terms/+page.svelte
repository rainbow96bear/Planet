<script lang="ts">
	import LegalLinks from '$lib/components/LegalLinks.svelte';
	import LegalText from '$lib/components/LegalText.svelte';
	import PageHead from '$lib/components/PageHead.svelte';
</script>

<svelte:head>
	<title>이용약관 · Planet</title>
	<meta property="og:title" content="이용약관 · Planet" />
	<meta property="og:description" content="Planet을 이용할 때 지켜야 할 약속" />
</svelte:head>

<div class="page narrow">
	<PageHead title="이용약관" />
	<LegalText doc="terms" />
	<LegalLinks />
</div>
