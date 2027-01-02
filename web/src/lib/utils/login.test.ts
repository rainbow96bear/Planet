import { describe, expect, it } from 'vitest';
import { inviterOf, isReturnable } from './login';

const ID = '3059dd66-0882-4ea5-bb88-82801eb6421f';

describe('isReturnable', () => {
	it('일정과 초대 페이지로만 돌아갈 수 있다', () => {
		expect(isReturnable(`/events/${ID}`)).toBe(true);
		expect(isReturnable('/invite/test_haru')).toBe(true);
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
		'/invite/',
		'/invite/a/b',
		'/invite/test_haru?x=1',
		'/\\evil.example'
	])('%j는 허용하지 않는다', (path) => {
		expect(isReturnable(path)).toBe(false);
	});
});

it('초대한 사람은 초대 페이지에서만 나온다', () => {
	expect(inviterOf('/invite/test_haru')).toBe('test_haru');
	expect(inviterOf(`/events/${ID}`)).toBeUndefined();
	expect(inviterOf('/invite/../x')).toBeUndefined();
	expect(inviterOf(undefined)).toBeUndefined();
});
