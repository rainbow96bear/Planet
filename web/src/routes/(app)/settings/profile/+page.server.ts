import { redirect } from '@sveltejs/kit';
import { canUploadImage } from '$lib/server/config';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, fetch }) => {
	const { user } = await parent();
	if (!user) redirect(302, '/login');
	return { user, canUploadImage: await canUploadImage(fetch) };
};
