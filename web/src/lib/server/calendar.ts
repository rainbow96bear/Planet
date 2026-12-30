import type { Cookies } from '@sveltejs/kit';
import type { CalendarEvent, OrbitEvent } from '$lib/types/event';
import { yearMonthInKst } from '$lib/utils/schedule';
import { fetchWithRefresh } from './fetchWithRefresh';

// 이번 달 일정을 불러온다. 실패한 목록은 null로 두어 화면에서 "일정 없음"과 구분한다.
export async function loadCalendar(
	userid: string,
	isOwner: boolean,
	cookies: Cookies,
	fetchFn: typeof fetch
) {
	const { year, month } = yearMonthInKst(new Date());

	const get = async <T>(path: string): Promise<T[] | null> => {
		const res = await fetchWithRefresh(
			`${path}?year=${year}&month=${month}`,
			{ method: 'GET' },
			cookies,
			fetchFn
		).catch(() => null);
		return res?.ok ? res.json() : null;
	};

	const [events, orbitEvents] = await Promise.all([
		get<CalendarEvent>(`/users/${userid}/events`),
		isOwner ? get<OrbitEvent>('/me/orbit-events') : []
	]);
	return { year, month, events, orbitEvents };
}
