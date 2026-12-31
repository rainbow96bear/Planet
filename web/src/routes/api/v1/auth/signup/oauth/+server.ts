import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { GO_API_URL } from '$env/static/private';
import { setSessionCookies } from '$lib/server/fetchWithRefresh';
import { takeNext } from '$lib/server/loginNext';

export const POST: RequestHandler = async ({ request, fetch, cookies }) => {
	const tempToken = cookies.get('temp_token');
	if (!tempToken) {
		return json({ error: { message: '로그인 정보가 만료됐습니다' } }, { status: 401 });
	}

	const res = await fetch(`${GO_API_URL}/api/v1/auth/signup/oauth`, {
		method: 'POST',
		// Content-Type은 fetch가 FormData를 보고 boundary와 함께 정한다.
		headers: { Authorization: `Bearer ${tempToken}` },
		body: await request.formData()
	});
	const data = await res.json();
	// 닉네임 중복 등으로 실패하면 고쳐서 다시 보낼 수 있도록 temp_token을 남겨 둔다.
	if (!res.ok) return json(data, { status: res.status });

	cookies.delete('temp_token', { path: '/' });
	setSessionCookies(cookies, data);
	return json({ next: takeNext(cookies) });
};
