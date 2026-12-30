import type { ParamMatcher } from '@sveltejs/kit';

export const match = ((param): param is 'kakao' | 'naver' =>
	param === 'kakao' || param === 'naver') satisfies ParamMatcher;
