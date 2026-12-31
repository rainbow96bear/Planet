import { page } from '$app/state';
import { assignTones, personTone, type Tone } from '$lib/utils/personTone';

let source: string[] | undefined;
let assigned = new Map<string, Tone>();

// 로그인한 사람의 눈에 보이는 색. 나는 민트, 내가 Orbit한 사람끼리는 되도록 다른 색이다.
// 달력, 피드, 프로필 사진이 모두 이 함수를 써야 한 사람이 어디서나 같은 색으로 보인다.
export function toneOf(nickname: string): Tone {
	const user = page.data.user;
	if (nickname === user?.nickname) return 'self';

	const names: string[] | undefined = user?.orbit_nicknames;
	if (names !== source) {
		source = names;
		assigned = assignTones(names ?? []);
	}
	return assigned.get(nickname) ?? personTone(nickname);
}
