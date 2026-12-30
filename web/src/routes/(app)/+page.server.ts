import { loadCalendar } from '$lib/server/calendar';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, cookies, fetch }) => {
	const { user } = await parent();
	return { calendar: user && (await loadCalendar(user.id, true, cookies, fetch)) };
};
