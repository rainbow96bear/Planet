import { GO_API_URL } from '$env/static/private';
import { env } from '$env/dynamic/private';

// Go API를 호출하는 모든 코드는 이 함수를 쓴다. path는 '/events'처럼 /api/v1 뒤의 경로다.
// INTERNAL_API_KEY는 이 웹 서버가 보낸 요청임을 API에 증명한다.
export function callApi(
	fetchFn: typeof fetch,
	path: string,
	init: RequestInit = {}
): Promise<Response> {
	const headers = new Headers(init.headers);
	if (env.INTERNAL_API_KEY) headers.set('X-Internal-Key', env.INTERNAL_API_KEY);
	return fetchFn(`${GO_API_URL}/api/v1${path}`, { ...init, headers });
}
