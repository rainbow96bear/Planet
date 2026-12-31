import { redirect } from '@sveltejs/kit';
import { loadUsers } from '$lib/server/users';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, cookies, fetch }) => {
	const { user } = await parent();
	if (!user) redirect(302, '/login');
	return { blocked: await loadUsers('/me/blocks', cookies, fetch) };
};
