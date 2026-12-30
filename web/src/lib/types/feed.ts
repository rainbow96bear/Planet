export interface Feed {
	feed_id: string;
	actor_id: string;
	actor_username: string;
	actor_nickname: string;
	actor_profile_image: string;
	type: 'event.created' | 'event.completed';
	event_id: string;
	event_title?: string;
	event_start_at: string;
	like_count: number;
	cheer_count: number;
	is_liked: boolean;
	is_cheered: boolean;
	created_at: string;
}
