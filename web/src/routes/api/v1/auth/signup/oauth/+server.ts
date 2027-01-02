import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { callApi } from '$lib/server/api';
import { setSessionCookies } from '$lib/server/fetchWithRefresh';
import { takeNext } from '$lib/server/loginNext';
import { inviterOf } from '$lib/utils/login';

export const POST: RequestHandler = async ({ request, fetch, cookies, locals }) => {
	const tempToken = cookies.get('temp_token');
	if (!tempToken) {
		// API의 AUTH-202와 같은 오류
		const error = {
			code: 'AUTH-202',
			message: '로그인 정보가 만료됐습니다',
			request_id: locals.requestId
		};
		return json({ error }, { status: 401 });
	}

	const res = await callApi(fetch, '/auth/signup/oauth', {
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
	const next = takeNext(cookies);
	const inviter = inviterOf(next);
	if (inviter) await orbit(fetch, inviter, data.access_token);
	return json({ next });
};

// 초대한 사람을 Orbit한다. 비공개 계정이면 요청이 된다.
// 실패해도 가입은 끝났으므로 막지 않는다. 이어서 보이는 초대한 사람의 프로필에서 직접 Orbit할 수 있다.
async function orbit(fetchFn: typeof fetch, username: string, accessToken: string) {
	const headers = { Authorization: `Bearer ${accessToken}` };
	const res = await callApi(fetchFn, `/profiles/${encodeURIComponent(username)}`, { headers });
	if (!res.ok) return;
	const { id } = await res.json();
	await callApi(fetchFn, `/users/${id}/orbit`, { method: 'POST', headers });
}
