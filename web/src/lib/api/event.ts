import type { CalendarEvent, EventBody, OrbitEvent } from '$lib/types/event';
import { request } from './client';

export const getEventsByMonth = (userid: string, year: number, month: number) =>
	request<CalendarEvent[]>(`/users/${userid}/events?year=${year}&month=${month}`);

// 내가 Orbit한 사람들의 일정. 항상 로그인한 본인 기준이다.
export const getOrbitEventsByMonth = (year: number, month: number) =>
	request<OrbitEvent[]>(`/me/orbit-events?year=${year}&month=${month}`);

export const createEvent = (body: EventBody) =>
	request<CalendarEvent>('/events', { method: 'POST', json: body });

export const updateEvent = (id: string, body: EventBody) =>
	request<CalendarEvent>(`/events/${id}`, { method: 'PATCH', json: body });

export const deleteEvent = (id: string) => request(`/events/${id}`, { method: 'DELETE' });

export const setEventCompletion = (id: string, isCompleted: boolean) =>
	request(`/events/${id}/completion`, { method: 'PUT', json: { is_completed: isCompleted } });
