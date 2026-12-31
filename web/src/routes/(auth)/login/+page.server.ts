import { redirect } from '@sveltejs/kit';
import { env } from '$env/dynamic/private';
import { disabledReason } from '$lib/server/disabled';
import { rememberNext } from '$lib/server/loginNext';
import { isReturnable } from '$lib/utils/login';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, url, cookies }) => {
	const { user } = await parent();
	const next = url.searchParams.get('next');
	if (user) redirect(302, isReturnable(next) ? next : '/');
	rememberNext(cookies, next);

	const error = url.searchParams.get('error');
	return {
		error,
		disabled:
			error === 'disabled'
				? { reason: disabledReason(cookies), email: env.SUPPORT_EMAIL ?? '' }
				: null
	};
};
