import type {
	CalendarEvent,
	EventBody,
	EventRepeat,
	EventScope,
	OrbitEvent
} from '$lib/types/event';
import { request } from './client';

export const getEventsByMonth = (userid: string, year: number, month: number) =>
	request<CalendarEvent[]>(`/users/${userid}/events?year=${year}&month=${month}`);

// 내가 Orbit한 사람들의 일정. 항상 로그인한 본인 기준이다.
export const getOrbitEventsByMonth = (year: number, month: number) =>
	request<OrbitEvent[]>(`/me/orbit-events?year=${year}&month=${month}`);

export const createEvent = (body: EventBody & { repeat?: EventRepeat }) =>
	request<CalendarEvent>('/events', { method: 'POST', json: body });

export const updateEvent = (id: string, body: EventBody, scope: EventScope) =>
	request<CalendarEvent>(`/events/${id}?scope=${scope}`, { method: 'PATCH', json: body });

export const deleteEvent = (id: string, scope: EventScope) =>
	request(`/events/${id}?scope=${scope}`, { method: 'DELETE' });

export const setEventCompletion = (id: string, isCompleted: boolean) =>
	request(`/events/${id}/completion`, { method: 'PUT', json: { is_completed: isCompleted } });

// 다른 사람의 일정을 내 일정에 추가하고, 간다고 표시할지 정한다. 이미 추가했으면 참여 표시만 바뀐다.
export const copyEvent = (id: string, going: boolean, remindBefore: number | null) =>
	request(`/events/${id}/copy`, { method: 'POST', json: { going, remind_before: remindBefore } });

export const removeCopy = (id: string) => request(`/events/${id}/copy`, { method: 'DELETE' });
