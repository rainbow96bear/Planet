import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { GO_API_URL } from '$env/static/private';
import { setSessionCookies } from '$lib/server/fetchWithRefresh';

// 아이디·비밀번호 로그인. 화면에는 노출하지 않고 로컬 개발과 테스트에 사용한다.
export const POST: RequestHandler = async ({ request, fetch, cookies }) => {
	const res = await fetch(`${GO_API_URL}/api/v1/auth/login`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: await request.text()
	});
	const data = await res.json();
	if (!res.ok) return json(data, { status: res.status });

	setSessionCookies(cookies, data);
	return json({ username: data.username });
};
