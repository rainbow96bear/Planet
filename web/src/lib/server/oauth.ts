import {
	KAKAO_REDIRECT_URI,
	KAKAO_REST_API_KEY,
	NAVER_CLIENT_ID,
	NAVER_REDIRECT_URI
} from '$env/static/private';
import { redirect, type Cookies, type RequestEvent } from '@sveltejs/kit';
import { callApi } from './api';
import type { ErrorRef } from '$lib/utils/errorRef';
import { rememberDisabledReason } from './disabled';
import { refOf } from './fail';
import { setSessionCookies } from './fetchWithRefresh';
import { logError } from './log';
import { takeNext } from './loginNext';

export type Provider = 'kakao' | 'naver';

const PROVIDERS: Record<Provider, { url: string; clientId: string; redirectUri: string }> = {
	kakao: {
		url: 'https://kauth.kakao.com/oauth/authorize',
		clientId: KAKAO_REST_API_KEY,
		redirectUri: KAKAO_REDIRECT_URI
	},
	naver: {
		url: 'https://nid.naver.com/oauth2.0/authorize',
		clientId: NAVER_CLIENT_ID,
		redirectUri: NAVER_REDIRECT_URI
	}
};

const TEN_MINUTES = 60 * 10;

const stateCookie = (provider: Provider) => `oauth_state_${provider}`;

// state는 로그인을 시작한 브라우저와 콜백을 받은 브라우저가 같은지 확인하는 일회용 값이다.
// 제공자 사이트에서 돌아오는 이동에도 쿠키가 실려야 하므로 sameSite는 lax여야 한다.
export function authorizeUrl(cookies: Cookies, provider: Provider): string {
	const { url, clientId, redirectUri } = PROVIDERS[provider];
	const state = crypto.randomUUID();
	cookies.set(stateCookie(provider), state, {
		httpOnly: true,
		sameSite: 'lax',
		path: '/',
		maxAge: TEN_MINUTES
	});
	const params = new URLSearchParams({
		response_type: 'code',
		client_id: clientId,
		redirect_uri: redirectUri,
		state
	});
	return `${url}?${params}`;
}

// 로그인 화면에 오류 번호를 전한다.
export const failedLoginPath = (ref?: ErrorRef) =>
	'/login?error=oauth' + (ref ? `&code=${ref.code}&id=${ref.requestId}` : '');

export async function handleOAuthCallback(
	{ url, fetch, cookies, locals }: Pick<RequestEvent, 'url' | 'fetch' | 'cookies' | 'locals'>,
	provider: Provider
): Promise<never> {
	const code = url.searchParams.get('code');
	const state = url.searchParams.get('state');
	const savedState = cookies.get(stateCookie(provider));
	cookies.delete(stateCookie(provider), { path: '/' });

	// 동의 화면에서 취소하고 돌아온 경우
	if (url.searchParams.get('error') === 'access_denied') redirect(302, '/login');
	if (!code) {
		// 앱 설정이 틀렸을 때 제공자가 이유를 적어 돌려보낸다.
		const reason = url.searchParams.get('error_description') ?? url.searchParams.get('error');
		const ref = { code: 'AUTH-206', requestId: locals.requestId };
		logError(ref.requestId, 'oauth provider error', {
			code: ref.code,
			provider,
			error: reason?.slice(0, 200)
		});
		redirect(302, failedLoginPath(ref));
	}
	// 이 브라우저에서 시작하지 않은 요청. 홈 화면 앱에서 시작했는데 다른 브라우저로 돌아온 경우도 있다.
	if (!state || !savedState || state !== savedState) redirect(302, '/login?error=state');

	// code 검증과 사용자 ID 조회는 Go 백엔드가 제공자에게 직접 한다.
	const res = await callApi(fetch, '/auth/login/oauth', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ provider, code, state })
	});
	if (res.status === 403) {
		await rememberDisabledReason(cookies, res);
		redirect(302, '/login?error=disabled');
	}
	if (!res.ok) redirect(302, failedLoginPath(await refOf(res)));
	const data = await res.json();

	// 신규 사용자 → 첫 프로필 설정으로
	if (data.is_new_user) {
		cookies.set('temp_token', data.temp_token, {
			httpOnly: true,
			path: '/',
			maxAge: TEN_MINUTES // Go 백엔드 GenerateTempToken 만료 시간과 일치
		});
		redirect(302, '/welcome');
	}

	setSessionCookies(cookies, data);
	redirect(302, takeNext(cookies));
}
