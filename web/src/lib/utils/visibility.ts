import type { Visibility } from '$lib/types/event';

export const VISIBILITY_OPTIONS: { value: Visibility; label: string; help: string }[] = [
	{ value: 'private', label: '나만 보기', help: '나만 볼 수 있습니다.' },
	{ value: 'orbiters', label: 'Orbit 공개', help: '나를 Orbit한 사람만 볼 수 있습니다.' },
	{ value: 'public', label: '전체 공개', help: '로그인하지 않은 사람도 볼 수 있습니다.' }
];

export function visibilityLabel(value: Visibility): string {
	return VISIBILITY_OPTIONS.find((option) => option.value === value)?.label ?? '';
}
