import type { Notification, PushSettings } from '$lib/types/notification';
import { request } from './client';
import { after } from './page';

export const getUnreadCount = async (): Promise<number> =>
	(await request<{ count: number }>('/notifications/unread-count')).count;

// last를 주면 그 다음부터 이어서 가져온다.
export const getNotifications = (last?: Notification) =>
	request<Notification[]>('/notifications' + (last ? after(last) : ''));

export const markAllRead = () => request('/notifications/read-all', { method: 'PATCH' });

// push_public_key가 빈 문자열이면 서버에 푸시가 설정되지 않은 것이다.
export const getPushSettings = () =>
	request<PushSettings & { push_public_key: string }>('/me/notification-settings');

export const updatePushSettings = (settings: Partial<PushSettings>) =>
	request('/me/notification-settings', { method: 'PATCH', json: settings });

export const savePushSubscription = (subscription: PushSubscription) =>
	request('/me/push-subscription', { method: 'PUT', json: subscription.toJSON() });

export const deletePushSubscription = (endpoint: string) =>
	request('/me/push-subscription', { method: 'DELETE', json: { endpoint } });
