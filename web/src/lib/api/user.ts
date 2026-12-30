import type {
	OrbitStatus,
	OrbitStatusResponse,
	UpdateProfileRequest,
	UpdateProfileResponse
} from '$lib/types/user';

async function send(url: string, method: string): Promise<Response> {
	const res = await fetch(url, { method });
	if (!res.ok) {
		const body = await res.json().catch(() => null);
		throw new Error(body?.error?.message ?? '서버 오류');
	}
	return res;
}

// 상대가 승인을 켜 두었으면 'pending', 아니면 바로 'accepted'가 돌아온다.
export const enterOrbit = async (userid: string): Promise<OrbitStatus> => {
	const res = await send(`/api/v1/users/${userid}/orbit`, 'POST');
	return ((await res.json()) as OrbitStatusResponse).orbit_status;
};

// Orbit 해제와 요청 취소에 함께 쓴다.
export const leaveOrbit = async (userid: string): Promise<void> => {
	await send(`/api/v1/users/${userid}/orbit`, 'DELETE');
};

export const acceptOrbiter = async (userid: string): Promise<void> => {
	await send(`/api/v1/orbiters/${userid}/accept`, 'POST');
};

// 요청 거절과 내보내기에 함께 쓴다.
export const removeOrbiter = async (userid: string): Promise<void> => {
	await send(`/api/v1/orbiters/${userid}`, 'DELETE');
};

export const updateProfile = async (
	userid: string,
	body: UpdateProfileRequest
): Promise<UpdateProfileResponse> => {
	const res = await fetch(`/api/v1/users/${userid}`, {
		method: 'PATCH',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body)
	});

	if (!res.ok) {
		const data = await res.json();
		throw new Error(data.error?.message ?? '수정에 실패했습니다.');
	}

	return res.json();
};

export async function uploadProfileImage(
	userid: string,
	file: File
): Promise<{ profile_image: string }> {
	const formData = new FormData();
	formData.append('profile_image', file);

	const res = await fetch(`/api/v1/users/${userid}/profile-image`, {
		method: 'POST',
		body: formData
	});
	if (!res.ok) throw new Error('profile image upload failed');
	return res.json();
}

export async function deleteProfileImage(userid: string): Promise<void> {
	const res = await fetch(`/api/v1/users/${userid}/profile-image`, {
		method: 'DELETE'
	});
	if (!res.ok) throw new Error('profile image delete failed');
}
