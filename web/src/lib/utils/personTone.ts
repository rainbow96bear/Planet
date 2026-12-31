// 사람마다 다른 색을 이름으로 고른다.
// 색은 app.css의 --tone-*에 있다. 민트(self)는 나를 뜻하므로 고르지 않는다.
const TONES = ['coral', 'lavender', 'amber', 'blue', 'rose', 'olive'] as const;
export type Tone = (typeof TONES)[number] | 'self';

export const personTone = (name: string): Tone => TONES[preferred(name)];

// 여러 사람에게 되도록 겹치지 않게 색을 나눈다. 이름으로 고른 색이 이미 쓰였으면 덜 쓰인 다음 색을 준다.
// 앞사람의 색은 뒷사람이 늘어나도 바뀌지 않는다.
export function assignTones(names: string[]): Map<string, Tone> {
	const used: number[] = TONES.map(() => 0);
	const tones = new Map<string, Tone>();
	for (const name of names) {
		const least = Math.min(...used);
		let index = preferred(name);
		while (used[index] > least) index = (index + 1) % TONES.length;
		used[index]++;
		tones.set(name, TONES[index]);
	}
	return tones;
}

function preferred(name: string): number {
	let hash = 0;
	for (const char of name) hash = (hash * 31 + char.codePointAt(0)!) >>> 0;
	// 비슷한 이름이 같은 색으로 몰리지 않도록 윗자리까지 섞는다.
	hash ^= hash >>> 13;
	return (hash >>> 0) % TONES.length;
}
