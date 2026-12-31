<script lang="ts">
	import Icon from './Icon.svelte';

	let { title, url }: { title: string; url: string } = $props();

	let message = $state('');

	// 휴대폰은 카카오톡 등을 고르는 공유 창을, PC는 링크 복사를 쓴다.
	async function share() {
		message = '';
		try {
			if (matchMedia('(pointer: coarse)').matches && navigator.share) {
				await navigator.share({ title, url });
			} else {
				await navigator.clipboard.writeText(url);
				message = '링크를 복사했습니다.';
			}
		} catch (e) {
			if (e instanceof DOMException && e.name === 'AbortError') return; // 공유 창을 닫음
			message = `공유하지 못했습니다. 주소를 직접 복사해 주세요: ${url}`;
		}
	}
</script>

<button type="button" class="btn block" onclick={share}><Icon name="share" size={18} />공유</button>
<p class="hint" role="status">{message}</p>

<style>
	p {
		overflow-wrap: anywhere;
		text-align: center;
	}
	p:empty {
		display: none;
	}
</style>
