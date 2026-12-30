// 일정을 볼 수 있는 범위. 작성자 본인은 항상 볼 수 있다.
export type Visibility = 'private' | 'orbiters' | 'public';

export interface CalendarEvent {
	id: string;
	title: string;
	description: string;
	start_at: string;
	end_at: string;
	is_completed: boolean;
	visibility: Visibility;
	// 시작 몇 분 전에 알릴지. null이면 알리지 않는다. 다른 사람의 일정은 항상 null이다.
	remind_before: number | null;
}

// 등록과 수정에 보내는 값
export interface EventBody {
	title: string;
	description?: string;
	start_at: string;
	end_at: string;
	visibility: Visibility;
	remind_before: number | null;
}

// 내가 Orbit한 사람이 나에게 공개한 일정. 작성자 정보가 있고 완료 여부는 없다.
export interface OrbitEvent {
	id: string;
	user_id: string;
	nickname: string;
	profile_image: string;
	title: string;
	start_at: string;
	end_at: string;
}

export interface OrbitLaneItem {
	event: OrbitEvent;
	startMin: number;
	endMin: number;
}
