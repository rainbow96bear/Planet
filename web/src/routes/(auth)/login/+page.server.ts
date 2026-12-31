import { redirect } from '@sveltejs/kit';
import { disabledReason } from '$lib/server/disabled';
import { rememberNext } from '$lib/server/loginNext';
import { toRef } from '$lib/utils/errorRef';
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
		ref: toRef(url.searchParams.get('code'), url.searchParams.get('id')),
		disabled: error === 'disabled' ? { reason: disabledReason(cookies) } : null
	};
};
