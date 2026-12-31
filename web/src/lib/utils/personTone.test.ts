import { describe, expect, it } from 'vitest';
import { personTone } from './personTone';

describe('personTone', () => {
	it('같은 이름은 항상 같은 색이고, 나를 뜻하는 민트는 쓰지 않는다', () => {
		expect(personTone('민수')).toBe(personTone('민수'));
		for (const name of ['민수', '지윤', 'a', '']) expect(personTone(name)).not.toBe('self');
	});

	it('여러 사람에게 색이 고르게 나뉜다', () => {
		const counts = new Map<string, number>();
		for (let i = 0; i < 600; i++) {
			const tone = personTone(`사용자${i}`);
			counts.set(tone, (counts.get(tone) ?? 0) + 1);
		}
		expect(counts.size).toBe(6);
		expect(Math.min(...counts.values())).toBeGreaterThan(60);
	});
});
