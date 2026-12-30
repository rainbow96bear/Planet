import { GO_API_URL } from '$env/static/private';
import { json, redirect, type Cookies, type RequestEvent } from '@sveltejs/kit';

type Provider = 'kakao' | 'naver';

const TEN_MINUTES = 60 * 10;

const stateCookie = (provider: Provider) => `oauth_state_${provider}`;

// 로그인을 시작한 브라우저와 콜백을 받은 브라우저가 같은지 확인하기 위한 일회용 값.
// 제공자 사이트에서 돌아오는 이동에도 쿠키가 실려야 하므로 sameSite는 lax여야 한다.
export function createOAuthState(cookies: Cookies, provider: Provider): string {
	const state = crypto.randomUUID();
	cookies.set(stateCookie(provider), state, {
		httpOnly: true,
		sameSite: 'lax',
		path: '/',
		maxAge: TEN_MINUTES
	});
	return state;
}

export async function handleOAuthCallback(
	{ url, fetch, cookies }: Pick<RequestEvent, 'url' | 'fetch' | 'cookies'>,
	provider: Provider
): Promise<Response> {
	const code = url.searchParams.get('code');
	const state = url.searchParams.get('state');
	const savedState = cookies.get(stateCookie(provider));
	cookies.delete(stateCookie(provider), { path: '/' });

	if (!state || !savedState || state !== savedState) {
		return json({ error: '잘못된 요청입니다. 다시 로그인해 주세요.' }, { status: 400 });
	}
	if (!code) {
		return json({ error: 'code가 없습니다' }, { status: 400 });
	}

	// code 검증과 사용자 ID 조회는 Go 백엔드가 제공자에게 직접 한다.
	const res = await fetch(`${GO_API_URL}/api/v1/auth/login/oauth`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ provider, code, state })
	});
	if (!res.ok) {
		return json({ error: '로그인 처리에 실패했습니다' }, { status: 502 });
	}
	const data = await res.json();

	// 신규 사용자 → 회원가입 페이지로
	if (data.is_new_user) {
		cookies.set('temp_token', data.temp_token, {
			httpOnly: true,
			path: '/',
			maxAge: TEN_MINUTES // Go 백엔드 GenerateTempToken 만료 시간과 일치
		});
		redirect(302, '/signup/oauth');
	}

	// 기존 사용자 → 메인으로
	cookies.set('access_token', data.access_token, {
		httpOnly: true,
		path: '/',
		maxAge: 60 * 60 // Go 백엔드 GenerateAccessToken 만료 시간과 일치
	});
	cookies.set('refresh_token', data.refresh_token, {
		httpOnly: true,
		path: '/',
		maxAge: 60 * 60 * 24 * 7 // Go 백엔드 GenerateRefreshToken 만료 시간과 일치
	});
	redirect(302, '/');
}
