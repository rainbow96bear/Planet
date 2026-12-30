import { error, redirect } from '@sveltejs/kit';
import { fetchWithRefresh } from '$lib/server/fetchWithRefresh';
import type { Orbiter } from '$lib/types/user';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, cookies, fetch }) => {
	const { user } = await parent();
	if (!user) redirect(302, '/login');

	const list = async (status: 'pending' | 'accepted'): Promise<Orbiter[]> => {
		const res = await fetchWithRefresh(
			`/orbiters?status=${status}`,
			{ method: 'GET' },
			cookies,
			fetch
		).catch(() => null);
		if (!res?.ok) error(502, '목록을 불러오지 못했습니다.');
		return res.json();
	};

	const [requests, orbiters] = await Promise.all([list('pending'), list('accepted')]);
	return { requests, orbiters };
};
