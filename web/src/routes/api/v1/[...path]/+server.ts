import { error, json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { fetchWithRefresh } from '$lib/server/fetchWithRefresh';

// 브라우저 요청에 토큰을 붙여 Go API로 전달한다.
// 새 API는 여기에 파일을 추가하지 않아도 된다. 권한은 Go API가 검사한다.
//
// auth는 응답에 토큰이 들어 있어 전달하지 않는다. 브라우저에 토큰을 노출하지 않도록
// 필요한 것만 routes/api/v1/auth 아래에 따로 만든다.
const handler: RequestHandler = async ({ params, url, request, cookies, fetch }) => {
	const segments = params.path.split('/');
	if (segments[0] === 'auth' || segments.some((s) => s === '' || s === '.' || s === '..')) {
		error(404, 'Not Found');
	}

	const headers = new Headers();
	const contentType = request.headers.get('content-type');
	if (contentType) headers.set('content-type', contentType);

	// 토큰을 갱신해 다시 보낼 수 있도록 본문을 미리 읽어 둔다.
	const hasBody = request.method !== 'GET' && request.method !== 'HEAD';
	const res = await fetchWithRefresh(
		`/${segments.map(encodeURIComponent).join('/')}${url.search}`,
		{ method: request.method, headers, body: hasBody ? await request.arrayBuffer() : undefined },
		cookies,
		fetch
	).catch(() => null);
	if (!res) {
		return json({ error: { message: '서버에 연결하지 못했습니다.' } }, { status: 503 });
	}

	const noBody = res.status === 204;
	return new Response(noBody ? null : res.body, {
		status: res.status,
		headers: noBody ? {} : { 'content-type': res.headers.get('content-type') ?? 'application/json' }
	});
};

export const GET = handler;
export const POST = handler;
export const PUT = handler;
export const PATCH = handler;
export const DELETE = handler;
