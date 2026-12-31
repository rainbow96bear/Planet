import type { IconName } from '$lib/components/Icon.svelte';
import type { Visibility } from '$lib/types/event';

export const VISIBILITY_OPTIONS: {
	value: Visibility;
	label: string;
	icon: IconName;
	help: string;
}[] = [
	{ value: 'private', label: '나만 보기', icon: 'lock', help: '나만 볼 수 있습니다.' },
	{
		value: 'orbiters',
		label: 'Orbit 공개',
		icon: 'people',
		help: '나를 Orbit한 사람만 볼 수 있습니다.'
	},
	{
		value: 'public',
		label: '전체 공개',
		icon: 'globe',
		help: '로그인하지 않은 사람도 볼 수 있습니다.'
	}
];

const find = (value: Visibility) => VISIBILITY_OPTIONS.find((option) => option.value === value)!;

export const visibilityLabel = (value: Visibility) => find(value).label;
export const visibilityIcon = (value: Visibility) => find(value).icon;
