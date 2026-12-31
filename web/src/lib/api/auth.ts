import type { CheckUsernameResponse, CreateOAuthUserBody } from '$lib/types/auth';
import { request } from './client';

// 가입하면 바로 로그인된다. next는 이어서 보여줄 주소다.
export const createOAuthUser = async (body: CreateOAuthUserBody, profileImage?: File | null) => {
	const form = new FormData();
	Object.entries(body).forEach(([key, value]) => form.append(key, String(value)));
	if (profileImage) form.append('profile_image', profileImage);
	return request<{ next: string }>('/auth/signup/oauth', { method: 'POST', form });
};

export const checkUsername = (username: string) =>
	request<CheckUsernameResponse>(`/auth/check?username=${encodeURIComponent(username)}`);

export const logout = () => request('/auth/logout', { method: 'POST' });
