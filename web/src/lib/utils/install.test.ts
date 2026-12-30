import { describe, expect, it } from 'vitest';
import { installWay } from './install';

const IPHONE =
	'Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Mobile/15E148 Safari/604.1';
const MAC =
	'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Safari/605.1.15';
const ANDROID =
	'Mozilla/5.0 (Linux; Android 15) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Mobile Safari/537.36';

describe('installWay', () => {
	it.each([
		['설치 창을 띄울 수 있으면 그 방법', ANDROID, 5, true, 'prompt'],
		['설치 창이 없는 Android', ANDROID, 5, false, 'menu'],
		['iPhone', IPHONE, 5, false, 'ios'],
		['Mac이라고 알리는 iPad', MAC, 5, false, 'ios'],
		['iPhone의 카카오톡', `${IPHONE} KAKAOTALK 25.8.0`, 5, false, 'kakaotalk'],
		['네이버 앱', `${ANDROID} NAVER(inapp; search; 2000; 12.10.4)`, 5, false, 'inapp'],
		['Mac', MAC, 0, false, null]
	])('%s', (_, ua, touch, hasPrompt, expected) => {
		expect(installWay(ua, touch, hasPrompt)).toBe(expected);
	});
});
