import { json } from '@sveltejs/kit';
import type { RequestHandler } from '@sveltejs/kit';
import { GO_API_URL } from '$env/static/private';

export const POST: RequestHandler = async ({ request, fetch, cookies }) => {
	const formData = await request.formData();
	const tempToken = cookies.get('temp_token');

	if (!tempToken) {
		return json({ error: '인증 정보가 없습니다' }, { status: 401 });
	}

	const res = await fetch(`${GO_API_URL}/api/v1/auth/signup/oauth`, {
		method: 'POST',
		headers: {
			Authorization: `Bearer ${tempToken}`
			// Content-Type은 지정하지 않음 — fetch가 FormData를 보고
			// boundary 포함된 multipart Content-Type을 자동으로 설정함
		},
		body: formData
	});
	const data = await res.json();

	// 닉네임 중복 등으로 실패하면 고쳐서 다시 보낼 수 있도록 남겨 둔다.
	if (res.ok) cookies.delete('temp_token', { path: '/' });

	return json(data, { status: res.status });
};
