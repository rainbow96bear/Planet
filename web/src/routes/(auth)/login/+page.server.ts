import { redirect } from '@sveltejs/kit';
import { callApi } from '$lib/server/api';
import { getConfig } from '$lib/server/config';
import { disabledReason, rememberDisabledReason } from '$lib/server/disabled';
import { refOf } from '$lib/server/fail';
import { setSessionCookies } from '$lib/server/fetchWithRefresh';
import { rememberNext, takeNext } from '$lib/server/loginNext';
import { failedLoginPath } from '$lib/server/oauth';
import { toRef } from '$lib/utils/errorRef';
import { isReturnable } from '$lib/utils/login';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, url, cookies, fetch }) => {
	const { user } = await parent();
	const next = url.searchParams.get('next');
	if (user) redirect(302, isReturnable(next) ? next : '/');
	rememberNext(cookies, next);

	const error = url.searchParams.get('error');
	return {
		error,
		testAccounts: (await getConfig(fetch)).testAccounts,
		ref: toRef(url.searchParams.get('code'), url.searchParams.get('id')),
		disabled: error === 'disabled' ? { reason: disabledReason(cookies) } : null
	};
};

export const actions: Actions = {
	// 로컬 테스트 계정. API는 TEST_DATA를 켰을 때만 이 주소를 연다.
	test: async ({ request, fetch, cookies }) => {
		const username = (await request.formData()).get('username');
		const res = await callApi(fetch, '/auth/login/test', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ username })
		});
		if (res.status === 403) {
			await rememberDisabledReason(cookies, res);
			redirect(303, '/login?error=disabled');
		}
		if (!res.ok) redirect(303, failedLoginPath(await refOf(res)));

		setSessionCookies(cookies, await res.json());
		redirect(303, takeNext(cookies));
	}
};
