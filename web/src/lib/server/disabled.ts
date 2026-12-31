import type { Cookies } from '@sveltejs/kit';

// 정지된 이유는 개인적인 내용이라 주소에 싣지 않고, 잠깐 쓰는 쿠키로 로그인 화면에 전한다.
const COOKIE = 'disabled_reason';
const FIVE_MINUTES = 60 * 5;

export async function rememberDisabledReason(cookies: Cookies, res: Response) {
	const body = await res.json().catch(() => null);
	cookies.set(COOKIE, body?.error?.reason ?? '', {
		httpOnly: true,
		path: '/login',
		maxAge: FIVE_MINUTES
	});
}

export const disabledReason = (cookies: Cookies) => cookies.get(COOKIE) ?? '';
