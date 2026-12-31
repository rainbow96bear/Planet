export type ReactionType = 'like' | 'cheer';

export interface ToggleReactionBody {
	type: ReactionType;
}

// 한 일정의 반응 수와 내가 누른 반응
export interface Reactions {
	like_count: number;
	cheer_count: number;
	is_liked: boolean;
	is_cheered: boolean;
}
