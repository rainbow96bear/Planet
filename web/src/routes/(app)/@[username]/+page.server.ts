import { error } from '@sveltejs/kit';
import { loadCalendar } from '$lib/server/calendar';
import { failLoad } from '$lib/server/fail';
import { fetchWithRefresh } from '$lib/server/fetchWithRefresh';
import type { ProfileDetail } from '$lib/types/user';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, fetch, cookies, parent }) => {
	await parent(); // 토큰 갱신을 레이아웃에서 한 번만 하도록 먼저 기다린다

	const res = await fetchWithRefresh(
		`/profiles/${encodeURIComponent(params.username)}`,
		{ method: 'GET' },
		cookies,
		fetch
	);
	if (res.status === 404) {
		// 없는 사용자와 지금 볼 수 없는 사용자를 API가 구분해 안내한다.
		const body = await res.json().catch(() => null);
		error(404, `${body?.error?.message ?? '존재하지 않는 사용자입니다'}.`);
	}
	if (!res.ok) await failLoad(res, '프로필을 불러오지 못했습니다.');

	const profile = (await res.json()) as ProfileDetail;
	return {
		profile,
		calendar: await loadCalendar(profile.id, profile.is_owner, cookies, fetch)
	};
};
