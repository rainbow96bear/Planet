export type OrbitStatus = 'none' | 'pending' | 'accepted';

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

export interface UserProfile {
	id: string;
	username: string;
	nickname: string;
	profile_image: string | null;
	orbit_approval: boolean;
}

export interface ProfileDetail extends UserProfile {
	is_owner: boolean;
	orbit_status: OrbitStatus;
	gravity: number;
	orbit: number;
}

export interface SearchedUser {
	userid: string;
	username: string;
	nickname: string;
	profile_image: string;
	is_orbiting: boolean;
}
