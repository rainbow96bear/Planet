// 사용자가 적은 주소를 누를 수 있는 형태로 바꾼다. 비어 있으면 빈 문자열, 주소가 아니면 null이다.
// 'example.com'처럼 앞부분을 빼고 적는 경우가 많아 https를 붙여 준다.
export function toWebLink(input: string): string | null {
	const text = input.trim();
	if (!text) return '';
	try {
		const url = new URL(/^[a-z][a-z0-9+.-]*:/i.test(text) ? text : `https://${text}`);
		const isWeb = url.protocol === 'https:' || url.protocol === 'http:';
		return isWeb && url.hostname.includes('.') ? url.href : null;
	} catch {
		return null;
	}
}

// 어디로 가는 링크인지 알 수 있게 실제로 연결되는 사이트 이름을 보여준다.
export const siteOf = (link: string) => new URL(link).hostname.replace(/^www\./, '');

export const mapLink = (place: string) =>
	`https://map.kakao.com/link/search/${encodeURIComponent(place)}`;
