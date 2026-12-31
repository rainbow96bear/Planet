import { request } from './client';

export type ReportReason = 'spam' | 'abuse' | 'sexual' | 'impersonation' | 'privacy' | 'other';

export interface ReportTarget {
	type: 'user' | 'event';
	id: string;
}

// 차단하면 서로의 Orbit도 함께 해제된다.
export const blockUser = (userid: string) => request(`/users/${userid}/block`, { method: 'PUT' });

export const unblockUser = (userid: string) =>
	request(`/users/${userid}/block`, { method: 'DELETE' });

export const sendReport = (target: ReportTarget, reason: ReportReason, detail: string) =>
	request('/reports', {
		method: 'POST',
		json: { target_type: target.type, target_id: target.id, reason, detail }
	});
