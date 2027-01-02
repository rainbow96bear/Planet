// 일정을 볼 수 있는 범위. 작성자 본인은 항상 볼 수 있다.
export type Visibility = 'private' | 'orbiters' | 'public';

export interface CalendarEvent {
	id: string;
	title: string;
	description: string;
	place: string;
	link: string; // http 또는 https 주소
	start_at: string;
	end_at: string;
	is_completed: boolean;
	visibility: Visibility;
	// 시작 몇 분 전에 알릴지. null이면 알리지 않는다. 다른 사람의 일정은 항상 null이다.
	remind_before: number | null;
	// 함께 등록한 반복 일정이 공유하는 ID. 다른 사람의 일정은 항상 null이다.
	series_id: string | null;
	// 운영자가 다른 사람에게 보이지 않게 했는지. 작성자 본인에게만 알려 준다.
	hidden?: boolean;
	// 다른 사람의 일정을 추가한 것이면 원래 일정. 작성자 본인에게만 알려 준다.
	copied_from_id?: string | null;
	// 추가한 뒤 원래 일정이 취소됐는지
	canceled?: boolean;
}

export interface EventAttendee {
	username: string;
	nickname: string;
	profile_image: string;
}

// 일정 상세 페이지. 완료 여부, 반복, 알림은 본인일 때만 의미가 있다.
export interface EventDetail extends CalendarEvent {
	owner_id: string;
	owner_username: string;
	owner_nickname: string;
	owner_profile_image: string;
	is_owner: boolean;
	hidden_reason?: string;
	like_count: number;
	cheer_count: number;
	is_liked: boolean;
	is_cheered: boolean;
	// 내 일정에 이미 추가했는지
	is_copied: boolean;
	is_going: boolean;
	going_count: number;
	// 가는 사람 중 내가 볼 수 있는 사람. 나는 빠져 있다.
	going_people: EventAttendee[];
}

// 등록과 수정에 보내는 값
export interface EventBody {
	title: string;
	description: string;
	place: string;
	link: string;
	start_at: string;
	end_at: string;
	visibility: Visibility;
	remind_before: number | null;
}

export type RepeatFreq = 'daily' | 'weekly' | 'monthly';

export interface EventRepeat {
	freq: RepeatFreq;
	// weekly에서 반복할 요일 (0은 일요일)
	weekdays?: number[];
	// 마지막 날 (YYYY-MM-DD). 시작하는 날부터 1년까지
	until: string;
}

// 반복 일정을 고치거나 지울 범위
export type EventScope = 'this' | 'following';

// 내가 Orbit한 사람이 나에게 공개한 일정. 작성자 정보가 있고 완료 여부는 없다.
export interface OrbitEvent {
	id: string;
	user_id: string;
	nickname: string;
	profile_image: string;
	title: string;
	place: string;
	start_at: string;
	end_at: string;
}

export interface OrbitLaneItem {
	event: OrbitEvent;
	startMin: number;
	endMin: number;
}
