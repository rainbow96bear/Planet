// 사람마다 다른 색을 이름으로 고른다. 같은 이름은 어느 화면에서나 같은 색이다.
// 색은 app.css의 --tone-*에 있다. 민트(self)는 나를 뜻하므로 고르지 않는다.
const TONES = ['coral', 'lavender', 'amber', 'blue', 'rose', 'olive'] as const;
export type Tone = (typeof TONES)[number] | 'self';

export function personTone(name: string): Tone {
	let hash = 0;
	for (const char of name) hash = (hash * 31 + char.codePointAt(0)!) >>> 0;
	// 비슷한 이름이 같은 색으로 몰리지 않도록 윗자리까지 섞는다.
	hash ^= hash >>> 13;
	return TONES[(hash >>> 0) % TONES.length];
}
