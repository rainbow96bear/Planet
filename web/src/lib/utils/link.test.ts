import { describe, expect, it } from 'vitest';
import { mapLink, siteOf, toWebLink } from './link';

describe('toWebLink', () => {
	it.each([
		['', ''],
		['  ', ''],
		['https://example.com/a?b=1', 'https://example.com/a?b=1'],
		['example.com/a', 'https://example.com/a'],
		[' http://example.com ', 'http://example.com/']
	])('%j → %j', (input, want) => {
		expect(toWebLink(input)).toBe(want);
	});

	it.each(['javascript:alert(1)', 'data:text/html,x', 'ftp://example.com', '그냥 글', 'localhost'])(
		'%j는 받지 않는다',
		(input) => {
			expect(toWebLink(input)).toBeNull();
		}
	);
});

it('보이는 사이트 이름은 실제로 연결되는 곳이다', () => {
	expect(siteOf('https://www.example.com/a')).toBe('example.com');
	expect(siteOf('https://kakao.com@evil.example/')).toBe('evil.example');
});

it('장소 이름에 기호가 있어도 지도 주소가 깨지지 않는다', () => {
	expect(mapLink('A/B?')).toBe('https://map.kakao.com/link/search/A%2FB%3F');
});
