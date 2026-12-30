import type { Notification } from '$lib/types/notification';
import { request } from './client';

export const getUnreadCount = async (): Promise<number> =>
	(await request<{ count: number }>('/notifications/unread-count')).count;

export const getNotifications = () => request<Notification[]>('/notifications');

export const markAllRead = () => request('/notifications/read-all', { method: 'PATCH' });
