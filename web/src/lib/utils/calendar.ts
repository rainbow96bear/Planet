import type { CalendarEvent, OrbitEvent } from '$lib/types/event';
import type { Tone } from './personTone';
import { formatTimeRange } from './schedule';

// 달력 칸에 표시할 일정 하나
export interface DayItem {
	id: string;
	title: string;
	tone: Tone;
	done: boolean;
	// 마우스를 올렸을 때 보여줄 전체 내용
	detail: string;
}

// owner는 이 달력이 다른 사람의 것일 때 그 사람의 닉네임이다.
export function toDayItems(
	events: CalendarEvent[],
	orbitEvents: OrbitEvent[],
	toneOf: (nickname: string) => Tone,
	owner?: string
): DayItem[] {
	const tone = owner === undefined ? 'self' : toneOf(owner);
	return [
		...events.map((e) => ({
			id: e.id,
			title: e.canceled ? `취소됨 · ${e.title}` : e.title,
			tone,
			done: e.is_completed || !!e.canceled,
			detail: `${formatTimeRange(e.start_at, e.end_at)} ${e.title}`
		})),
		...orbitEvents.map((e) => ({
			id: e.id,
			title: e.title,
			tone: toneOf(e.nickname),
			done: false,
			detail: `${formatTimeRange(e.start_at, e.end_at)} ${e.title} · ${e.nickname}`
		}))
	];
}

// 칸에 다 들어가지 않으면 마지막 줄을 "+n"으로 쓴다.
export function fitItems(items: DayItem[], rows: number): { shown: DayItem[]; hidden: DayItem[] } {
	if (items.length <= rows) return { shown: items, hidden: [] };
	return { shown: items.slice(0, rows - 1), hidden: items.slice(rows - 1) };
}

// 좁은 화면의 점. 사람이 겹치면 한 번만 표시한다.
export const toDots = (items: DayItem[], max: number): Tone[] =>
	[...new Set(items.map((item) => item.tone))].slice(0, max);
