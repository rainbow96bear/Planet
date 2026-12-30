import type { RequestHandler } from './$types';
import { GO_API_URL } from '$env/static/private';
import { clearSessionCookies } from '$lib/server/fetchWithRefresh';

export const POST: RequestHandler = async ({ cookies, fetch }) => {
	const refreshToken = cookies.get('refresh_token');
	clearSessionCookies(cookies);

	// 서버의 세션까지 없애야 유출된 토큰도 쓸 수 없다.
	// 실패해도 이 브라우저에서는 로그아웃되므로 사용자를 막지 않는다.
	if (refreshToken) {
		await fetch(`${GO_API_URL}/api/v1/auth/logout`, {
			method: 'POST',
			headers: { Authorization: `Bearer ${refreshToken}` }
		}).catch((e) => console.error('logout failed', e));
	}
	return new Response(null, { status: 204 });
};
