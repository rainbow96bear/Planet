import { describe, expect, it } from 'vitest';
import { ALL_DAY_REMINDERS, isReminderPast } from './reminder';
import { toScheduleRange } from './schedule';

describe('isReminderPast', () => {
	const start = '2026-12-30T06:00:00.000Z'; // 한국 시간 15:00
	const at = (time: string) => new Date(`2026-12-30T${time}:00+09:00`).getTime();

	it('알릴 시각이 지났는지 판단한다', () => {
		expect(isReminderPast(start, 10, at('14:49'))).toBe(false);
		expect(isReminderPast(start, 10, at('14:50'))).toBe(true);
	});

	it('종일 일정은 당일 오전 9시와 전날 오후 9시에 알린다', () => {
		const { start_at } = toScheduleRange(2026, 12, 31, null);
		const times = ALL_DAY_REMINDERS.map(({ value }) =>
			new Date(new Date(start_at).getTime() - value * 60_000).toISOString()
		);
		expect(times).toEqual(['2026-12-31T00:00:00.000Z', '2026-12-30T12:00:00.000Z']);
	});
});
