import { refOf } from '$lib/server/fail';
import { fetchWithRefresh } from '$lib/server/fetchWithRefresh';
import type { SearchedUser } from '$lib/types/user';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ fetch, cookies, url }) => {
	const q = url.searchParams.get('q')?.trim() ?? '';
	if (!q) return { q, users: [] };

	const res = await fetchWithRefresh(
		`/search/users?q=${encodeURIComponent(q)}`,
		{ method: 'GET' },
		cookies,
		fetch
	);

	// null은 검색하지 못한 것, 빈 배열은 결과가 없는 것이다.
	const users: SearchedUser[] | null = res.ok ? ((await res.json()) ?? []) : null;
	return { q, users, ref: res.ok ? undefined : await refOf(res) };
};
