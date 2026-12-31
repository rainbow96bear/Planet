// 오류 번호. code는 무엇이 잘못됐는지, requestId는 언제 누구에게 일어난 일인지 찾는 값이다.
// API의 코드는 api/internal/errcode에, 전체 설명은 docs/ERRORS.md에 있다.
export type ErrorRef = { code: string; requestId: string };

// 웹에서 나는 오류의 코드. 번호 규칙은 API와 같다.
export const WEB = {
	screenFailed: 'WEB-901', // 브라우저에서 화면을 그리거나 동작을 처리하다 실패
	apiUnreachable: 'WEB-902', // 웹 서버가 API 서버에 연결하지 못함
	renderFailed: 'WEB-903', // 웹 서버의 코드에서 실패
	uncaught: 'WEB-904' // 브라우저에서 처리하지 않은 오류. 화면에는 보이지 않는다
} as const;

// 받아 적을 때 헷갈리는 글자(0 O 1 I L U)는 뺀다. api/internal/trace와 같아야 한다.
const ALPHABET = '23456789ABCDEFGHJKMNPQRSTVWXYZ';

export const newRequestId = (): string =>
	Array.from(crypto.getRandomValues(new Uint8Array(8)), (n) => ALPHABET[n % ALPHABET.length]).join(
		''
	);

export const formatRef = (ref: ErrorRef): string => `${ref.code} · ${ref.requestId}`;

// API의 오류 응답에서 번호를 꺼낸다.
export function refOfBody(body: unknown): ErrorRef | undefined {
	const error = (body as { error?: { code?: unknown; request_id?: unknown } } | null)?.error;
	return toRef(error?.code, error?.request_id);
}

// 주소로 전달된 값도 받으므로, 형식이 맞지 않으면 화면에 보여주지 않는다.
export function toRef(code: unknown, requestId: unknown): ErrorRef | undefined {
	return typeof code === 'string' &&
		typeof requestId === 'string' &&
		/^[A-Z]{3,5}-\d{3}$/.test(code) &&
		/^[2-9A-Z]{8}$/.test(requestId)
		? { code, requestId }
		: undefined;
}
