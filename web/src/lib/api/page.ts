// 최신순 목록을 이어서 볼 때 쓴다. API가 한 번에 주는 개수(feedPageSize, notificationPageSize)와 같아야 한다.
export const PAGE_SIZE = 20;

// 한 쪽을 다 채워 왔으면 뒤에 더 있을 수 있다.
export const mayHaveMore = (items: unknown[]) => items.length === PAGE_SIZE;

// 마지막으로 본 항목 다음부터 달라는 쿼리. 시각은 서버가 준 문자열을 그대로 돌려보낸다.
export const after = (last: { created_at: string; id: string }) =>
	`?${new URLSearchParams({ before: last.created_at, before_id: last.id })}`;
