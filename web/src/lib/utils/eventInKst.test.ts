import { describe, expect, it } from 'vitest';
import { formatEventInKst } from './schedule';

describe('formatEventInKst', () => {
	it.each([
		['2027-01-04T00:00:00Z', '2027-01-04T01:30:00Z', '2027년 1월 4일 월요일 09:00–10:30'],
		// UTC로는 전날이다.
		['2026-12-31T15:00:00Z', '2027-01-01T14:59:59Z', '2027년 1월 1일 금요일 종일']
	])('%s', (start, end, expected) => {
		expect(formatEventInKst(start, end)).toBe(expected);
	});
});
