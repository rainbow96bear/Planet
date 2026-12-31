import { describe, expect, it } from 'vitest';
import { isReturnable } from './login';

const ID = '3059dd66-0882-4ea5-bb88-82801eb6421f';

describe('isReturnable', () => {
	it('일정 페이지로만 돌아갈 수 있다', () => {
		expect(isReturnable(`/events/${ID}`)).toBe(true);
	});

	it.each([
		null,
		'',
		'/',
		`//evil.example/events/${ID}`,
		`https://evil.example/events/${ID}`,
		`/events/${ID}/../../x`,
		`/events/${ID}?x=1`,
		`/events/${ID}\n`,
		'/\\evil.example'
	])('%j는 허용하지 않는다', (path) => {
		expect(isReturnable(path)).toBe(false);
	});
});
