// 웹 서버의 로그. API와 같은 이름의 항목을 써서 같은 방법으로 찾는다. 규칙은 docs/LOGGING.md에 있다.
export function logError(requestId: string, msg: string, fields: Record<string, unknown>) {
	console.error(
		JSON.stringify({
			time: new Date().toISOString(),
			severity: 'ERROR',
			msg,
			request_id: requestId,
			...fields
		})
	);
}
