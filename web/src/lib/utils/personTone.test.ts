import { describe, expect, it } from 'vitest';
import { assignTones, personTone } from './personTone';

describe('assignTones', () => {
	const names = Array.from({ length: 14 }, (_, i) => `친구${i}`);

	it('여섯 명까지는 모두 다른 색이고, 넘으면 고르게 나눠 쓴다', () => {
		for (let start = 0; start < 8; start++) {
			expect(new Set(assignTones(names.slice(start, start + 6)).values()).size).toBe(6);
		}
		const counts = new Map<string, number>();
		for (const tone of assignTones(names).values()) counts.set(tone, (counts.get(tone) ?? 0) + 1);
		expect(Math.max(...counts.values())).toBe(3);
	});

	it('새 사람을 더해도 먼저 있던 사람의 색은 그대로다', () => {
		const before = [...assignTones(names.slice(0, 5))];
		expect([...assignTones(names)].slice(0, 5)).toEqual(before);
	});
});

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
