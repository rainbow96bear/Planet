import { error, redirect } from '@sveltejs/kit';
import { GO_API_URL } from '$env/static/private';
import { fetchWithRefresh } from '$lib/server/fetchWithRefresh';
import type { Orbiter } from '$lib/types/user';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, cookies, fetch }) => {
	const { user } = await parent();
	if (!user) redirect(302, '/login');

	const list = async (status: 'pending' | 'accepted'): Promise<Orbiter[]> => {
		const res = await fetchWithRefresh(
			`${GO_API_URL}/api/v1/orbiters?status=${status}`,
			{ method: 'GET' },
			cookies,
			fetch
		);
		if (!res.ok) error(500, '목록을 불러오지 못했습니다.');
		return res.json();
	};

	const [requests, orbiters] = await Promise.all([list('pending'), list('accepted')]);
	return { requests, orbiters };
};
