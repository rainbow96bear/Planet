import type { Cookies } from '@sveltejs/kit';
import type { ListedUser } from '$lib/types/user';
import { failLoad } from './fail';
import { fetchWithRefresh } from './fetchWithRefresh';

// 사람 목록을 주는 API를 부른다. 실패하면 오류 화면을 보여준다.
export async function loadUsers(
	path: string,
	cookies: Cookies,
	fetch: typeof globalThis.fetch
): Promise<ListedUser[]> {
	const res = await fetchWithRefresh(path, { method: 'GET' }, cookies, fetch);
	if (!res.ok) await failLoad(res, '목록을 불러오지 못했습니다.');
	return res.json();
}
