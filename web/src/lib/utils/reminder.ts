import { formatDay } from './date';

// 값은 시작 몇 분 전인지다. 종일 일정은 0시에 시작하므로 음수면 그날 아침이 된다.
export const TIMED_REMINDERS = [
	{ value: 0, label: '시작할 때' },
	{ value: 10, label: '10분 전' },
	{ value: 30, label: '30분 전' },
	{ value: 60, label: '1시간 전' },
	{ value: 24 * 60, label: '하루 전' }
];
export const ALL_DAY_REMINDERS = [
	{ value: -9 * 60, label: '당일 오전 9시' },
	{ value: 3 * 60, label: '전날 오후 9시' }
];

export const DEFAULT_REMINDER = 10;

export function isReminderPast(startIso: string, before: number, now = Date.now()): boolean {
	return new Date(startIso).getTime() - before * 60_000 <= now;
}

// 예: 12월 30일 수요일 15:00, 12월 30일 수요일 종일
export function formatEventWhen(startIso: string, timeRange: string): string {
	return `${formatDay(new Date(startIso))} ${timeRange}`;
}
