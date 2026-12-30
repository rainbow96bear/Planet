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
}

// 등록과 수정에 보내는 값
export interface EventBody {
	title: string;
	description?: string;
	start_at: string;
	end_at: string;
	visibility: Visibility;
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
