import { redirect } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { authorizeUrl } from '$lib/server/oauth';

export const GET: RequestHandler = ({ params, cookies }) => {
	redirect(302, authorizeUrl(cookies, params.provider));
};
