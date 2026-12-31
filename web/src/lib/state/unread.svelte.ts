import { getUnreadCount } from '$lib/api/notification';

// 안 읽은 알림 수. 상단 벨과 하단 메뉴가 함께 쓴다.
export const unread = $state({ count: 0 });

// 화면을 열 때 여러 곳에서 함께 부르므로, 방금 확인했으면 다시 묻지 않는다.
const RECENT = 5_000;
let checkedAt = 0;

export async function refreshUnread() {
	if (Date.now() - checkedAt < RECENT) return;
	checkedAt = Date.now();
	try {
		unread.count = await getUnreadCount();
	} catch {
		// 숫자를 못 가져와도 화면 사용에는 문제가 없으므로 이전 값을 유지한다.
	}
}
