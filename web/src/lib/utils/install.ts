// 이 브라우저에서 Planet을 홈 화면에 추가하는 방법
export type InstallWay =
	| 'prompt' // 브라우저가 설치 창을 띄워 준다 (Android, PC의 Chrome · Edge 등)
	| 'ios' // 공유 메뉴에서 직접 추가한다
	| 'menu' // 브라우저 메뉴에서 직접 추가한다
	| 'kakaotalk' // 설치할 수 없는 앱 안의 브라우저. 기본 브라우저를 열어 줄 수 있다
	| 'inapp'; // 그 밖의 앱 안의 브라우저

export function installWay(
	userAgent: string,
	touchPoints: number,
	hasPrompt: boolean
): InstallWay | null {
	if (hasPrompt) return 'prompt';
	if (/KAKAOTALK/i.test(userAgent)) return 'kakaotalk';
	if (/NAVER\(inapp|Instagram|FBAN|FBAV|Line\//i.test(userAgent)) return 'inapp';
	// iPad의 Safari는 자신을 Mac이라고 알리므로 터치 지원 여부로 구분한다.
	if (/iPhone|iPad|iPod/.test(userAgent) || (/Macintosh/.test(userAgent) && touchPoints > 1)) {
		return 'ios';
	}
	return /Android/.test(userAgent) ? 'menu' : null;
}
