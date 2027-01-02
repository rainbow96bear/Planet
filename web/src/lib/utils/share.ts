// 휴대폰은 카카오톡 등을 고르는 공유 창을, PC는 링크 복사를 쓴다.
// 사용자에게 알릴 것이 없으면(공유 창이 이미 보여줬으면) 빈 문자열을 준다.
export async function shareLink(title: string, url: string): Promise<string> {
	try {
		if (matchMedia('(pointer: coarse)').matches && navigator.share) {
			await navigator.share({ title, url });
			return '';
		}
		await navigator.clipboard.writeText(url);
		return '링크를 복사했습니다.';
	} catch (e) {
		if (e instanceof DOMException && e.name === 'AbortError') return ''; // 공유 창을 닫음
		return `공유하지 못했습니다. 주소를 직접 복사해 주세요: ${url}`;
	}
}
