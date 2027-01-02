export interface Notification {
	id: string;
	type:
		| 'orbit_entered'
		| 'orbit_requested'
		| 'orbit_accepted'
		| 'comment'
		| 'reaction'
		| 'event_reminder'
		| 'event_hidden'
		| 'event_going'
		| 'event_changed'
		| 'event_canceled';
	is_read: boolean;
	created_at: string;
	actor_id: string;
	actor_username: string;
	actor_nickname: string;
	actor_profile_image: string;
	// 일정에 대한 알림에만 있다.
	event_id?: string;
	// event_로 시작하는 알림에만 있다.
	event_title?: string;
	// 내 달력에서 볼 알림(event_reminder, event_changed, event_canceled)에만 있다.
	event_start_at?: string;
	event_end_at?: string;
}

// 종류별로 푸시를 받을지. 꺼도 알림 목록에는 남는다.
export interface PushSettings {
	orbit: boolean;
	reaction: boolean;
	reminder: boolean;
}
