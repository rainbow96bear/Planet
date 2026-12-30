import { redirect } from '@sveltejs/kit';
import type { RequestHandler } from '@sveltejs/kit';
import { KAKAO_REST_API_KEY, KAKAO_REDIRECT_URI } from '$env/static/private';
import { createOAuthState } from '$lib/server/oauth';

export const GET: RequestHandler = async ({ cookies }) => {
	const params = new URLSearchParams();
	params.append('response_type', 'code');
	params.append('client_id', KAKAO_REST_API_KEY);
	params.append('redirect_uri', KAKAO_REDIRECT_URI);
	params.append('state', createOAuthState(cookies, 'kakao'));

	throw redirect(302, `https://kauth.kakao.com/oauth/authorize?${params}`);
};
