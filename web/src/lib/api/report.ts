import { version } from '$app/environment';
import { page } from '$app/state';
import { newRequestId, WEB, type ErrorRef } from '$lib/utils/errorRef';

// 한 번 연 화면에서 같은 오류가 끝없이 나도 이만큼만 보낸다.
const MAX_REPORTS = 5;

const sent = new Map<string, ErrorRef>();

// 우리가 고칠 수 없는 오류: 확장 프로그램, 내용을 알 수 없는 외부 스크립트, 브라우저의 무해한 경고
const NOISE = /^Script error|ResizeObserver loop|-extension:\/\//;

// 브라우저에서 난 오류를 서버 로그에 남기고, 화면에 보여줄 번호를 돌려준다.
// 보내지 않은 오류에는 번호가 없다. 알려 줘도 찾을 수 없기 때문이다.
export function reportError(e: unknown, code: string = WEB.screenFailed): ErrorRef | undefined {
	const message = e instanceof Error ? `${e.name}: ${e.message}` : String(e);
	const stack = (e instanceof Error && e.stack) || '';
	if (!navigator.onLine || NOISE.test(message) || NOISE.test(stack)) return;

	const key = message + stack;
	const before = sent.get(key);
	if (before || sent.size >= MAX_REPORTS) return before;

	const ref = { code, requestId: newRequestId() };
	sent.set(key, ref);
	fetch('/api/v1/client-errors', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		keepalive: true, // 화면을 떠나는 중에도 보낸다
		body: JSON.stringify({
			code,
			request_id: ref.requestId,
			message: message.slice(0, 500),
			stack: stack.slice(0, 4000),
			page: page.route.id ?? '', // 주소 대신 /@[username]처럼 누구의 화면인지 모르는 값
			version,
			browser: navigator.userAgent.slice(0, 300)
		})
	}).catch(() => {});
	return ref;
}
