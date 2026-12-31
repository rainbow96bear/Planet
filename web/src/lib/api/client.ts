// 브라우저에서 /api/v1로 보내는 요청을 한곳에서 처리한다.
export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string
	) {
		super(message);
	}
}

// 다시 시도해도 소용없는 오류(잘못 입력함, 이미 지운 일정, 권한 없음)는 서버가 준 이유를, 그 밖에는 fallback을 보여준다.
export const reasonOr = (e: unknown, fallback: string): string =>
	e instanceof ApiError && [400, 403, 404].includes(e.status) ? `${e.message}.` : fallback;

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
	const body = text ? JSON.parse(text) : undefined;
	if (!res.ok) {
		// Go API는 { error: { message } } 또는 { error: "..." } 형태로 오류를 준다.
		const message = body?.error?.message ?? body?.error;
		throw new ApiError(res.status, typeof message === 'string' ? message : '처리에 실패했습니다.');
	}
	return body as T;
}
