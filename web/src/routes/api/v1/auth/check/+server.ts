import type { RequestHandler } from './$types';
import { fetchWithRefresh } from '$lib/server/fetchWithRefresh';

export const GET: RequestHandler = async ({ fetch, url, cookies }) => {
	const query = new URLSearchParams({ username: url.searchParams.get('username') ?? '' });
	return fetchWithRefresh(`/auth/check?${query}`, { method: 'GET' }, cookies, fetch).then(
		(res) => new Response(res.body, { status: res.status })
	);
};
