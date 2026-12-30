export type OrbitStatus = 'none' | 'pending' | 'accepted';

export interface OrbitStatusResponse {
	orbit_status: OrbitStatus;
}

export interface Orbiter {
	user_id: string;
	username: string;
	nickname: string;
	profile_image: string;
	created_at: string;
}

export interface UpdateProfileRequest {
	nickname: string;
	orbit_approval?: boolean;
}

export interface UpdateProfileResponse {
	id: string;
	nickname: string;
}

export interface UserProfile {
	id: string;
	username: string;
	nickname: string;
	profile_image: string | null;
	orbit_approval: boolean;
}
