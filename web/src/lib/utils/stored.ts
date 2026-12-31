// 이 브라우저에만 남기는 표시. 저장소를 막아 둔 브라우저에서는 이번 방문 동안만 유지된다.
export function readFlag(key: string): string | null {
	try {
		return localStorage.getItem(key);
	} catch {
		return null;
	}
}

export function writeFlag(key: string, value: string) {
	try {
		localStorage.setItem(key, value);
	} catch {
		// 저장하지 못해도 기능에는 문제가 없다.
	}
}
