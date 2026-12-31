import { error } from '@sveltejs/kit';
import { env } from '$env/dynamic/private';
import { fetchWithRefresh } from '$lib/server/fetchWithRefresh';
import type { EventDetail } from '$lib/types/event';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, fetch, cookies, parent }) => {
	const { user } = await parent(); // 토큰 갱신을 레이아웃에서 한 번만 하도록 먼저 기다린다

	const res = await fetchWithRefresh(
		`/events/${encodeURIComponent(params.id)}`,
		{ method: 'GET' },
		cookies,
		fetch
	).catch(() => null);
	// 비공개 일정이 있다는 사실도 알리지 않도록 삭제된 일정과 똑같이 안내한다.
	if (res?.status === 404) {
		error(
			404,
			user
				? '삭제됐거나 나에게 공개되지 않은 일정입니다.'
				: '삭제됐거나 공개되지 않은 일정입니다. 로그인하면 볼 수 있는 일정일 수도 있습니다.'
		);
	}
	if (!res?.ok) error(502, '일정을 불러오지 못했습니다.');

	const event = (await res.json()) as EventDetail;
	return { event, supportEmail: event.hidden ? (env.SUPPORT_EMAIL ?? '') : '' };
};
