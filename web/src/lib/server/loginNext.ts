import type { Cookies } from '@sveltejs/kit';
import { isReturnable } from '$lib/utils/login';

// 로그인을 마친 뒤 돌아갈 주소. 카카오 · 네이버를 다녀오는 동안 쿠키에 둔다.
const COOKIE = 'login_next';

export function rememberNext(cookies: Cookies, next: string | null) {
	if (!isReturnable(next)) return;
	cookies.set(COOKIE, next, { httpOnly: true, sameSite: 'lax', path: '/', maxAge: 60 * 10 });
}

export function takeNext(cookies: Cookies): string {
	const next = cookies.get(COOKIE);
	cookies.delete(COOKIE, { path: '/' });
	return isReturnable(next) ? next : '/';
}
