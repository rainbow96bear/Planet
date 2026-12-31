export interface Notification {
	id: string;
	type:
		| 'orbit_entered'
		| 'orbit_requested'
		| 'orbit_accepted'
		| 'comment'
		| 'reaction'
		| 'event_reminder'
		| 'event_hidden';
	is_read: boolean;
	created_at: string;
	actor_id: string;
	actor_username: string;
	actor_nickname: string;
	actor_profile_image: string;
	// 일정에 대한 알림에만 있다.
	event_id?: string;
	// 내 일정에 대한 알림(event_reminder, event_hidden)에만 있다.
	event_title?: string;
	// event_reminder에만 있다.
	event_start_at?: string;
	event_end_at?: string;
}

// 종류별로 푸시를 받을지. 꺼도 알림 목록에는 남는다.
export interface PushSettings {
	orbit: boolean;
	reaction: boolean;
	reminder: boolean;
}
