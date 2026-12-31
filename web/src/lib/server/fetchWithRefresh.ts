import type { Cookies } from '@sveltejs/kit';
import { callApi } from './api';

// 새 access token을 돌려준다. 로그인하지 않았으면 null, 확인하지 못했으면 실패한 응답이다.
async function refreshSession(
	cookies: Cookies,
	fetchFn: typeof fetch
): Promise<string | null | Response> {
	const refreshToken = cookies.get('refresh_token');
	if (!refreshToken) return null;

	const res = await callApi(fetchFn, '/auth/refresh', {
		method: 'POST',
		headers: { Authorization: `Bearer ${refreshToken}` }
	});
	if (res.status === 401) {
		// 로그아웃했거나 만료 · 정지 · 탈퇴한 세션
		clearSessionCookies(cookies);
		return null;
	}
	// 일시적인 장애로 로그인이 풀리면 안 되므로 쿠키를 남긴다.
	if (!res.ok) return res;

	const data = await res.json();
	setSessionCookies(cookies, data);
	return data.access_token;
}

export function clearSessionCookies(cookies: Cookies) {
	cookies.delete('access_token', { path: '/' });
	cookies.delete('refresh_token', { path: '/' });
}

// 만료 시간은 Go 백엔드의 AccessTokenTTL, sessionTTL과 일치해야 한다.
export function setSessionCookies(
	cookies: Cookies,
	tokens: { access_token: string; refresh_token: string }
) {
	cookies.set('access_token', tokens.access_token, {
		httpOnly: true,
		path: '/',
		maxAge: 60 * 15
	});
	cookies.set('refresh_token', tokens.refresh_token, {
		httpOnly: true,
		path: '/',
		maxAge: 60 * 60 * 24 * 30
	});
}

// Go API를 로그인한 사용자의 토큰으로 호출하고, 만료됐으면 한 번 갱신해 다시 시도한다.
// path는 '/events'처럼 /api/v1 뒤의 경로다.
export async function fetchWithRefresh(
	path: string,
	options: RequestInit,
	cookies: Cookies,
	fetchFn: typeof fetch
): Promise<Response> {
	const call = (token: string | null | undefined) => {
		const headers = new Headers(options.headers);
		if (token) headers.set('Authorization', `Bearer ${token}`);
		return callApi(fetchFn, path, { ...options, headers });
	};

	// access_token 쿠키가 만료돼 사라졌으면 먼저 갱신한다. 그대로 호출하면
	// 로그인이 선택인 API가 비로그인으로 응답해, 볼 수 있는 일정이 빠진다.
	const token = cookies.get('access_token') ?? (await refreshSession(cookies, fetchFn));
	if (token instanceof Response) return token;
	const res = await call(token);
	if (res.status !== 401 || !token) return res;

	const renewed = await refreshSession(cookies, fetchFn);
	if (renewed instanceof Response) return renewed;
	return renewed ? call(renewed) : res;
}
