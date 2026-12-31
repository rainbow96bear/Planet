<script lang="ts">
	import { formatRef, type ErrorRef } from '$lib/utils/errorRef';

	// 서버 고장일 때만 있다. 이 번호로 docs/ERRORS.md의 방법대로 로그를 찾는다.
	let { of }: { of?: ErrorRef } = $props();
</script>

{#if of}<p class="hint">오류 번호 <b>{formatRef(of)}</b></p>{/if}

<style>
	b {
		display: inline-block;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
		user-select: all; /* 한 번 눌러 통째로 복사한다 */
	}
</style>
