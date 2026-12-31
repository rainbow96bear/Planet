import { GO_API_URL } from '$env/static/private';
import { json, type Handle, type HandleFetch, type HandleServerError } from '@sveltejs/kit';
import { logError } from '$lib/server/log';
import { newRequestId, WEB } from '$lib/utils/errorRef';

const REQUEST_ID = 'X-Request-ID';

const DEFAULT_TITLE = 'Planet';
const DEFAULT_DESCRIPTION = '일정을 기록하고, 보여주고 싶은 사람에게만 공유하는 캘린더';

// 카카오톡 등에 링크를 보냈을 때 보이는 미리보기 정보를 넣는다.
// 화면을 브라우저에서 그리는 페이지는 HTML에 제목이 없어 서비스 소개로 채운다.
function previewTags(origin: string, html: string): string {
	const tags = [
		'<meta property="og:site_name" content="Planet" />',
		'<meta property="og:type" content="website" />',
		`<meta property="og:image" content="${origin}/og.png" />`,
		'<meta property="og:image:width" content="1200" />',
		'<meta property="og:image:height" content="630" />',
		'<meta name="twitter:card" content="summary_large_image" />'
	];
	if (!html.includes('property="og:title"')) {
		tags.push(
			`<meta property="og:title" content="${DEFAULT_TITLE}" />`,
			`<meta property="og:description" content="${DEFAULT_DESCRIPTION}" />`
		);
	}
	return tags.join('\n\t\t');
}

const SECURITY_HEADERS = {
	'X-Content-Type-Options': 'nosniff',
	'X-Frame-Options': 'DENY',
	'Referrer-Policy': 'strict-origin-when-cross-origin',
	'Permissions-Policy': 'camera=(), microphone=(), geolocation=(), payment=()',
	'Cross-Origin-Opener-Policy': 'same-origin'
};

export const handle: Handle = async ({ event, resolve }) => {
	event.locals.requestId = newRequestId();
	const response = await resolve(event, {
		transformPageChunk: ({ html }) =>
			html.replace('%planet.preview%', () => previewTags(event.url.origin, html))
	});

	for (const [name, value] of Object.entries(SECURITY_HEADERS)) response.headers.set(name, value);
	// 한 번 접속한 브라우저는 1년 동안 https로만 연결한다.
	if (event.url.protocol === 'https:') {
		response.headers.set('Strict-Transport-Security', 'max-age=31536000');
	}
	// 일정과 프로필이 브라우저나 중간 서버에 저장되지 않게 한다.
	if (event.url.pathname.startsWith('/api/')) response.headers.set('Cache-Control', 'no-store');
	response.headers.set(REQUEST_ID, event.locals.requestId);
	return response;
};

// API로 보내는 모든 요청에 번호를 실어, 웹과 API의 로그를 같은 번호로 찾을 수 있게 한다.
// 연결하지 못했을 때도 API의 오류와 같은 모양으로 돌려줘 부르는 쪽이 한 가지로 처리한다.
export const handleFetch: HandleFetch = async ({ event, request, fetch }) => {
	if (!request.url.startsWith(GO_API_URL)) return fetch(request);

	const { requestId } = event.locals;
	request.headers.set(REQUEST_ID, requestId);
	try {
		return await fetch(request);
	} catch (e) {
		const code = WEB.apiUnreachable;
		logError(requestId, 'api unreachable', { code, route: event.route.id, error: String(e) });
		const message = '서버에 연결하지 못했습니다';
		return json({ error: { code, message, request_id: requestId } }, { status: 503 });
	}
};

export const handleError: HandleServerError = ({ event, error, status, message }) => {
	if (status === 404) return { message };
	const code = WEB.renderFailed;
	const { requestId } = event.locals;
	logError(requestId, 'web request failed', {
		code,
		route: event.route.id,
		error: String(error),
		stack: error instanceof Error ? error.stack : undefined
	});
	return { message: '잠시 후 다시 시도해 주세요.', ref: { code, requestId } };
};
