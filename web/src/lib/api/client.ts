import { formatRef, refOfBody, type ErrorRef } from '$lib/utils/errorRef';
import { reportError } from './report';

// 브라우저에서 /api/v1로 보내는 요청을 한곳에서 처리한다.
export class ApiError extends Error {
	constructor(
		readonly status: number, // 0은 인터넷 연결 문제
		message: string,
		readonly ref?: ErrorRef
	) {
		super(message);
	}
}

// 서버 고장이면 운영자가 찾을 수 있는 번호를 준다. 사용자가 고칠 수 있는 오류에는 번호가 필요 없다.
// API까지 가지 못한 오류(화면 코드의 문제)는 이때 서버에 알린다.
export function faultRef(e: unknown): ErrorRef | undefined {
	if (!(e instanceof ApiError)) return reportError(e);
	return e.status >= 500 ? e.ref : undefined;
}

// 고칠 수 있는 오류(잘못 입력함, 이미 지운 일정, 권한 없음)는 서버가 준 이유를, 그 밖에는 fallback과 번호를 보여준다.
export function errorText(e: unknown, fallback: string): string {
	if (e instanceof ApiError && e.status < 500) {
		if (e.status === 401) return '로그인이 만료됐습니다. 다시 로그인해 주세요.';
		return e.message.endsWith('.') ? e.message : `${e.message}.`;
	}
	const ref = faultRef(e);
	return ref ? `${fallback} (오류 번호 ${formatRef(ref)})` : fallback;
}

type Options = { method?: string; json?: unknown; form?: FormData };

export async function request<T = void>(path: string, options: Options = {}): Promise<T> {
	const { method = 'GET', json, form } = options;

	let res: Response;
	try {
		res = await fetch(`/api/v1${path}`, {
			method,
			headers: json === undefined ? undefined : { 'Content-Type': 'application/json' },
			body: form ?? (json === undefined ? undefined : JSON.stringify(json))
		});
	} catch {
		throw new ApiError(0, '인터넷 연결을 확인해 주세요.');
	}

	const text = await res.text();
	if (!res.ok) {
		const body = parseOrNull(text);
		throw new ApiError(res.status, body?.error?.message ?? '처리하지 못했습니다.', refOfBody(body));
	}
	return (text ? JSON.parse(text) : undefined) as T;
}

// 서버 앞의 중계 서비스가 낸 오류는 JSON이 아닐 수 있다.
function parseOrNull(text: string) {
	try {
		return JSON.parse(text);
	} catch {
		return null;
	}
}
