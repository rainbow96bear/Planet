export interface Notification {
	id: string;
	type: 'orbit_entered' | 'orbit_requested' | 'orbit_accepted' | 'comment' | 'reaction';
	is_read: boolean;
	created_at: string;
	actor_id: string;
	actor_username: string;
	actor_nickname: string;
	actor_profile_image: string;
}
