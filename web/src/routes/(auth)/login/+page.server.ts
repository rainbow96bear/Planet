import { redirect } from '@sveltejs/kit';
import { rememberNext } from '$lib/server/loginNext';
import { isReturnable } from '$lib/utils/login';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, url, cookies }) => {
	const { user } = await parent();
	const next = url.searchParams.get('next');
	if (user) redirect(302, isReturnable(next) ? next : '/');
	rememberNext(cookies, next);
	return { error: url.searchParams.get('error') };
};
