// Task/OrbitSchedule의 시작·종료 시각을 "하루 중 분(minute)" 단위로 계산하는 공용 유틸.
// MonthCalendar(미니 타임트랙), DayView(Orbit 타임라인), +page.svelte(Orbit 상세 모달
// 겹침 계산) 여러 곳에서 같은 기준으로 시간을 다뤄야 해서 한 곳에 모아둔다.

export const DAY_MINUTES = 24 * 60;

export function startMinutes(iso: string): number {
	const d = new Date(iso);
	return d.getHours() * 60 + d.getMinutes();
}

// 자정을 넘는 일정은 그날 안에서는 24:00로 잘라 표시한다
// (실제 end_at 데이터는 그대로 유지 — 문서 5번 원칙).
export function endMinutesClamped(startIso: string, endIso: string): number {
	const start = new Date(startIso);
	const end = new Date(endIso);
	if (
		end.getFullYear() !== start.getFullYear() ||
		end.getMonth() !== start.getMonth() ||
		end.getDate() !== start.getDate()
	) {
		return DAY_MINUTES;
	}
	return end.getHours() * 60 + end.getMinutes();
}

// 사용자가 고른 날짜와 시각("HH:MM")을 API로 보낼 UTC ISO 문자열로 바꾼다.
// 입력값은 사용자의 로컬 시각이므로, 뒤에 'Z'를 직접 붙이면 시차만큼 밀린다.
// times가 null이면 하루 종일(00:00:00 ~ 23:59:59) 일정이다.
export function toScheduleRange(
	year: number,
	month: number,
	day: number,
	times: { start: string; end: string } | null
): { start_at: string; end_at: string } {
	const toIso = (time: string, seconds = 0) => {
		const [hours, minutes] = time.split(':').map(Number);
		return new Date(year, month - 1, day, hours, minutes, seconds).toISOString();
	};
	return times
		? { start_at: toIso(times.start), end_at: toIso(times.end) }
		: { start_at: toIso('00:00'), end_at: toIso('23:59', 59) };
}

const KST_OFFSET_MS = 9 * 60 * 60 * 1000;

// 한국 시간 기준 연/월. 서버(Cloudflare Workers)는 UTC로 동작하므로
// getMonth()를 쓰면 매월 1일 00:00~09:00에 지난달이 나온다.
export function yearMonthInKst(date: Date): { year: number; month: number } {
	const shifted = new Date(date.getTime() + KST_OFFSET_MS);
	return { year: shifted.getUTCFullYear(), month: shifted.getUTCMonth() + 1 };
}
