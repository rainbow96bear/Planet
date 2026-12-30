// 브라우저에서 /api/v1로 보내는 요청을 한곳에서 처리한다.
export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string
	) {
		super(message);
	}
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
	const body = text ? JSON.parse(text) : undefined;
	if (!res.ok) {
		// Go API는 { error: { message } } 또는 { error: "..." } 형태로 오류를 준다.
		const message = body?.error?.message ?? body?.error;
		throw new ApiError(res.status, typeof message === 'string' ? message : '처리에 실패했습니다.');
	}
	return body as T;
}
