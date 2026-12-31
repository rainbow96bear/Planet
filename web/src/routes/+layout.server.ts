import { env } from '$env/dynamic/private';
import { error } from '@sveltejs/kit';
import { fetchWithRefresh } from '$lib/server/fetchWithRefresh';
import type { UserProfile } from '$lib/types/user';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ cookies, fetch, depends }) => {
	depends('app:user');
	// 처리방침과 문의 안내에 보여주는 공개 정보
	const operator = { name: env.OPERATOR_NAME ?? '', email: env.SUPPORT_EMAIL ?? '' };

	if (!cookies.get('access_token') && !cookies.get('refresh_token'))
		return { user: null, operator };

	const res = await fetchWithRefresh('/me', { method: 'GET' }, cookies, fetch).catch(() => null);
	if (res?.status === 401) return { user: null, operator };
	// 서버 장애를 로그아웃으로 보여주면 안 된다.
	if (!res?.ok) error(503, '서버에 연결하지 못했습니다. 잠시 후 다시 시도해 주세요.');

	return { user: (await res.json()) as UserProfile, operator };
};
