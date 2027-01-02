import { error, redirect } from '@sveltejs/kit';
import { callApi } from '$lib/server/api';
import { failLoad } from '$lib/server/fail';
import { rememberNext } from '$lib/server/loginNext';
import type { ProfileDetail } from '$lib/types/user';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, url, fetch, cookies, parent }) => {
	const { user } = await parent();
	// 이미 쓰고 있는 사람에게는 프로필을 보여주고, Orbit할지는 직접 정하게 한다.
	if (user) redirect(302, `/@${encodeURIComponent(params.username)}`);

	const res = await callApi(fetch, `/profiles/${encodeURIComponent(params.username)}`);
	if (res.status === 404) error(404, '초대한 사람을 찾을 수 없습니다.');
	if (!res.ok) await failLoad(res, '초대를 불러오지 못했습니다.');
	const { nickname, username, profile_image, orbit_approval } = (await res.json()) as ProfileDetail;

	rememberNext(cookies, url.pathname);
	return { inviter: { nickname, username, profile_image, orbit_approval } };
};
