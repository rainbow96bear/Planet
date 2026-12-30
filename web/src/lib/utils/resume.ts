// 홈 화면 앱은 닫지 않고 며칠씩 다시 열어 보므로, 자리를 비웠다 돌아오면 화면을 새로 고친다.
// 정리 함수를 돌려주므로 $effect에서 그대로 반환하면 된다.
export function onResume(refresh: () => void, awayMs = 60_000): () => void {
	let hiddenAt: number | null = null;
	const handle = () => {
		if (document.hidden) {
			hiddenAt = Date.now();
		} else if (hiddenAt !== null) {
			if (Date.now() - hiddenAt >= awayMs) refresh();
			hiddenAt = null;
		}
	};
	document.addEventListener('visibilitychange', handle);
	return () => document.removeEventListener('visibilitychange', handle);
}
