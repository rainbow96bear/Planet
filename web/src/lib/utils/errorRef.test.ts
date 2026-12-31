import { describe, expect, it } from 'vitest';
import { formatRef, newRequestId, refOfBody, toRef } from './errorRef';

describe('오류 번호', () => {
	it('API가 받아들이는 형식으로 만든다', () => {
		for (let i = 0; i < 200; i++) expect(newRequestId()).toMatch(/^[2-9A-HJKMNP-TV-Z]{8}$/);
	});

	it('API 응답에서 번호를 꺼낸다', () => {
		const ref = refOfBody({ error: { code: 'EVENT-901', request_id: '7F3K2A9Q', message: '' } });
		expect(ref && formatRef(ref)).toBe('EVENT-901 · 7F3K2A9Q');
	});

	it('번호가 없거나 형식이 다르면 보여주지 않는다', () => {
		expect(refOfBody(null)).toBeUndefined();
		expect(refOfBody({ error: '문제' })).toBeUndefined();
		expect(toRef('여기로 전화하세요', '7F3K2A9Q')).toBeUndefined();
		expect(toRef('EVENT-901', '010-1234')).toBeUndefined();
	});
});
