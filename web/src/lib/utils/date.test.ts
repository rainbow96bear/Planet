import { describe, expect, it } from 'vitest';
import { addMonths, fromDateInput, toDateInput } from './date';

describe('addMonths', () => {
	it.each([
		['2026-12-30', 3, '2027-03-30'],
		['2026-11-30', 3, '2027-02-28'],
		['2026-12-31', 12, '2027-12-31']
	])('%s에서 %i달 뒤는 %s', (from, months, expected) => {
		expect(toDateInput(addMonths(fromDateInput(from), months))).toBe(expected);
	});
});
