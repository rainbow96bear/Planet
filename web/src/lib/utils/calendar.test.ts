import { describe, expect, it } from 'vitest';
import type { CalendarEvent, OrbitEvent } from '$lib/types/event';
import { fitItems, toDayItems, toDots } from './calendar';
import { personTone } from './personTone';

const time = { start_at: '2026-12-31T06:00:00Z', end_at: '2026-12-31T07:00:00Z' };
const mine = (id: string) =>
	({ id, title: id, is_completed: false, ...time }) as unknown as CalendarEvent;
const orbit = (id: string, nickname: string) =>
	({ id, title: id, nickname, ...time }) as unknown as OrbitEvent;

describe('toDayItems', () => {
	it('내 일정은 민트, 다른 사람의 일정은 그 사람의 색이다', () => {
		const items = toDayItems([mine('a')], [orbit('b', '민수')], personTone);
		expect(items.map((i) => i.tone)).toEqual(['self', personTone('민수')]);
		expect(items[1].detail).toBe('15:00–16:00 b · 민수');
	});

	it('다른 사람의 달력에서는 주인의 색을 쓴다', () => {
		expect(toDayItems([mine('a')], [], personTone, '민수')[0].tone).toBe(personTone('민수'));
	});
});

describe('fitItems', () => {
	const items = (n: number) =>
		toDayItems(
			Array.from({ length: n }, (_, i) => mine(String(i))),
			[],
			personTone
		);

	it.each([
		[3, 4, 3, 0],
		[4, 4, 4, 0],
		[5, 4, 3, 2]
	])('일정 %i개, %i줄이면 %i개와 +%i', (count, rows, shown, more) => {
		const result = fitItems(items(count), rows);
		expect([result.shown.length, result.hidden.length]).toEqual([shown, more]);
	});
});

describe('toDots', () => {
	it('같은 사람의 일정이 여러 개여도 점은 하나다', () => {
		expect(
			toDots(toDayItems([mine('a'), mine('b')], [orbit('c', '민수')], personTone), 3)
		).toHaveLength(2);
	});
});
