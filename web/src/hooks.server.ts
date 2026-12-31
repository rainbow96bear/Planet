import type { Handle } from '@sveltejs/kit';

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
	return response;
};
