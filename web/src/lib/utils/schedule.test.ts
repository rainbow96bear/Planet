import { describe, expect, it } from 'vitest';
import {
	endMinutesClamped,
	formatTimeRange,
	startMinutes,
	toScheduleRange,
	yearMonthInKst
} from './schedule';

// 시간대는 vitest.config.ts에서 Asia/Seoul로 고정한다.
describe('toScheduleRange', () => {
	it('한국 시각을 UTC로 변환한다', () => {
		expect(toScheduleRange(2027, 1, 5, { start: '09:00', end: '10:30' })).toEqual({
			start_at: '2027-01-05T00:00:00.000Z',
			end_at: '2027-01-05T01:30:00.000Z'
		});
	});

	it('저장한 시각이 화면에 그대로 보인다', () => {
		const { start_at, end_at } = toScheduleRange(2027, 1, 5, { start: '09:00', end: '10:30' });
		expect(startMinutes(start_at)).toBe(9 * 60);
		expect(endMinutesClamped(start_at, end_at)).toBe(10 * 60 + 30);
	});

	it('하루 종일 일정은 그날 안에서 끝난다', () => {
		const { start_at, end_at } = toScheduleRange(2027, 1, 31, null);
		expect(start_at).toBe('2027-01-30T15:00:00.000Z');
		expect(end_at).toBe('2027-01-31T14:59:59.000Z');
		expect(new Date(end_at).getDate()).toBe(31);
	});
});

describe('formatTimeRange', () => {
	it('종일과 시간 일정을 구분한다', () => {
		const allDay = toScheduleRange(2027, 1, 5, null);
		const timed = toScheduleRange(2027, 1, 5, { start: '09:00', end: '10:30' });
		expect(formatTimeRange(allDay.start_at, allDay.end_at)).toBe('종일');
		expect(formatTimeRange(timed.start_at, timed.end_at)).toBe('09:00–10:30');
	});
});

describe('yearMonthInKst', () => {
	it('한국이 새해면 UTC가 작년이어도 1월이다', () => {
		expect(yearMonthInKst(new Date('2026-12-31T15:00:00Z'))).toEqual({ year: 2027, month: 1 });
	});

	it('한국 자정 직전은 아직 지난달이다', () => {
		expect(yearMonthInKst(new Date('2026-12-31T14:59:59Z'))).toEqual({ year: 2026, month: 12 });
	});
});
