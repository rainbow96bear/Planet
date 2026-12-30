import { GO_API_URL } from '$env/static/private';
import type { Cookies } from '@sveltejs/kit';

async function refreshSession(cookies: Cookies, fetchFn: typeof fetch): Promise<string | null> {
	const refreshToken = cookies.get('refresh_token');
	if (!refreshToken) return null;

	const res = await fetchFn(`${GO_API_URL}/api/v1/auth/refresh`, {
		method: 'POST',
		headers: { Authorization: `Bearer ${refreshToken}` }
	});
	if (!res.ok) {
		cookies.delete('access_token', { path: '/' });
		cookies.delete('refresh_token', { path: '/' });
		return null;
	}

	const data = await res.json();
	setSessionCookies(cookies, data);
	return data.access_token;
}

// 만료 시간은 Go 백엔드의 토큰 만료 시간과 일치해야 한다.
export function setSessionCookies(
	cookies: Cookies,
	tokens: { access_token: string; refresh_token: string }
) {
	cookies.set('access_token', tokens.access_token, {
		httpOnly: true,
		path: '/',
		maxAge: 60 * 60
	});
	cookies.set('refresh_token', tokens.refresh_token, {
		httpOnly: true,
		path: '/',
		maxAge: 60 * 60 * 24 * 7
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
		return fetchFn(`${GO_API_URL}/api/v1${path}`, { ...options, headers });
	};

	// access_token 쿠키가 만료돼 사라졌으면 먼저 갱신한다. 그대로 호출하면
	// 로그인이 선택인 API가 비로그인으로 응답해, 볼 수 있는 일정이 빠진다.
	const token = cookies.get('access_token') ?? (await refreshSession(cookies, fetchFn));
	const res = await call(token);
	if (res.status !== 401 || !token) return res;

	const renewed = await refreshSession(cookies, fetchFn);
	return renewed ? call(renewed) : res;
}
