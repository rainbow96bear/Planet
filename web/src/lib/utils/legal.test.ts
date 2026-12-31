import { readFileSync } from 'node:fs';
import { expect, it } from 'vitest';
import { LEGAL_DATE } from './legal';

// API는 가입할 때 동의한 버전을 저장한다. 화면에 보여준 문서와 다르면 무엇에 동의했는지 알 수 없다.
it('화면의 시행일과 API가 저장하는 버전이 같다', () => {
	const source = readFileSync('../api/internal/constants/terms.go', 'utf8');
	const versions = [...source.matchAll(/= "(\d{4}-\d{2}-\d{2})"/g)].map((m) => m[1]);
	expect(versions).toEqual([LEGAL_DATE, LEGAL_DATE]);
});
