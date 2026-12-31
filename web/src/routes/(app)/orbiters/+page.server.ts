import { redirect } from '@sveltejs/kit';
import { loadUsers } from '$lib/server/users';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, url, cookies, fetch }) => {
	const { user } = await parent();
	if (!user) redirect(302, '/login');

	const tab = url.searchParams.get('tab') === 'orbiting' ? 'orbiting' : 'orbiters';
	const path = tab === 'orbiting' ? '/me/orbits' : '/orbiters';
	const [pending, accepted] = await Promise.all([
		loadUsers(`${path}?status=pending`, cookies, fetch),
		loadUsers(`${path}?status=accepted`, cookies, fetch)
	]);
	return { tab, pending, accepted } as const;
};
