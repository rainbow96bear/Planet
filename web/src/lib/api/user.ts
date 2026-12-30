import type { OrbitStatus, UpdateProfileRequest } from '$lib/types/user';
import { request } from './client';

// 상대가 승인을 켜 두었으면 'pending', 아니면 바로 'accepted'가 돌아온다.
export const enterOrbit = async (userid: string): Promise<OrbitStatus> =>
	(await request<{ orbit_status: OrbitStatus }>(`/users/${userid}/orbit`, { method: 'POST' }))
		.orbit_status;

// Orbit 해제와 요청 취소에 함께 쓴다.
export const leaveOrbit = async (userid: string): Promise<void> => {
	await request(`/users/${userid}/orbit`, { method: 'DELETE' });
};

export const acceptOrbiter = (userid: string) =>
	request(`/orbiters/${userid}/accept`, { method: 'POST' });

// 요청 거절과 내보내기에 함께 쓴다.
export const removeOrbiter = (userid: string) =>
	request(`/orbiters/${userid}`, { method: 'DELETE' });

export const updateProfile = async (userid: string, body: UpdateProfileRequest): Promise<void> => {
	await request(`/users/${userid}`, { method: 'PATCH', json: body });
};

// 계정과 모든 데이터를 지운다. 되돌릴 수 없다.
export const deleteAccount = (username: string) =>
	request('/me', { method: 'DELETE', json: { username } });

export const uploadProfileImage = (userid: string, file: File) => {
	const form = new FormData();
	form.append('profile_image', file);
	return request<{ profile_image: string }>(`/users/${userid}/profile-image`, {
		method: 'POST',
		form
	});
};

export const deleteProfileImage = (userid: string) =>
	request(`/users/${userid}/profile-image`, { method: 'DELETE' });
