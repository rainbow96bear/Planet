// 순수 날짜 계산 유틸. eslint의 svelte/prefer-svelte-reactivity 규칙은 .svelte 파일
// 안의 new Date() 사용을 반응성 문제로 간주해 SvelteDate를 권하는데, 여기서 만드는
// Date 값들은 리렌더 사이에 in-place로 변형되지 않는 일회성 계산 결과라 해당 규칙이
// 의도한 문제(깊은 반응성 필요)와 무관하다. .ts 유틸로 분리해 규칙 스코프 밖에 둔다.

// anchor가 속한 주(일~토)의 Date 배열을 구한다.
export function getWeekDates(anchor: Date): Date[] {
	const dow = anchor.getDay();
	const sunday = new Date(anchor);
	sunday.setDate(anchor.getDate() - dow);
	return Array.from({ length: 7 }, (_, i) => {
		const d = new Date(sunday);
		d.setDate(sunday.getDate() + i);
		return d;
	});
}

// 주어진 날짜에서 days만큼 이동한 새 Date를 반환한다 (원본은 변경하지 않음).
export function shiftDate(date: Date, days: number): Date {
	const d = new Date(date);
	d.setDate(d.getDate() + days);
	return d;
}

export function isSameDay(a: Date, b: Date): boolean {
	return a.toDateString() === b.toDateString();
}

export const WEEKDAYS = ['일', '월', '화', '수', '목', '금', '토'];

// 예: 12월 30일 수요일
export function formatDay(d: Date): string {
	return `${d.getMonth() + 1}월 ${d.getDate()}일 ${WEEKDAYS[d.getDay()]}요일`;
}

// <input type="date">에 쓰는 YYYY-MM-DD (로컬 날짜 기준)
export function toDateInput(d: Date): string {
	const pad = (n: number) => String(n).padStart(2, '0');
	return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

// 예: 방금 전, 5분 전, 3시간 전, 2일 전
export function timeAgo(iso: string): string {
	const minutes = Math.floor((Date.now() - new Date(iso).getTime()) / 60_000);
	if (minutes < 1) return '방금 전';
	if (minutes < 60) return `${minutes}분 전`;
	const hours = Math.floor(minutes / 60);
	return hours < 24 ? `${hours}시간 전` : `${Math.floor(hours / 24)}일 전`;
}

// "YYYY-MM-DD"를 로컬 날짜로 바꾼다. new Date(문자열)은 UTC로 읽어 하루 밀릴 수 있다.
export function fromDateInput(value: string): Date {
	const [year, month, day] = value.split('-').map(Number);
	return new Date(year, month - 1, day);
}

// n달 뒤의 같은 날. 그달에 없는 날이면 말일로 맞춘다.
export function addMonths(date: Date, n: number): Date {
	const lastDay = new Date(date.getFullYear(), date.getMonth() + n + 1, 0).getDate();
	return new Date(date.getFullYear(), date.getMonth() + n, Math.min(date.getDate(), lastDay));
}
