import { FEED_PATHS } from '$lib/api/feed';
import { fetchWithRefresh } from '$lib/server/fetchWithRefresh';
import type { Feed } from '$lib/types/feed';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, url, cookies, fetch }) => {
	const { user } = await parent();
	// Orbit 피드는 로그인해야 볼 수 있다.
	const tab: 'orbit' | 'all' = user && url.searchParams.get('tab') !== 'all' ? 'orbit' : 'all';

	const res = await fetchWithRefresh(FEED_PATHS[tab], { method: 'GET' }, cookies, fetch).catch(
		() => null
	);

	// null은 불러오지 못한 것, 빈 배열은 활동이 없는 것이다.
	const feeds: Feed[] | null = res?.ok ? ((await res.json()) ?? []) : null;
	return { tab, feeds };
};
