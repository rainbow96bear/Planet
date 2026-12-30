import type { ReactionType } from '$lib/types/reaction';
import { request } from './client';

export const addEventReaction = (eventId: string, type: ReactionType) =>
	request(`/events/${eventId}/reactions`, { method: 'POST', json: { type } });

export const removeEventReaction = (eventId: string, type: ReactionType) =>
	request(`/events/${eventId}/reactions`, { method: 'DELETE', json: { type } });
