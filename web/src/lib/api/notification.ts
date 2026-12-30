export const getUnreadCount = async (): Promise<number> => {
	const res = await fetch('/api/v1/notifications/unread-count');
	if (!res.ok) {
		const err = await res.json();
		throw new Error(err.error ?? '서버 오류');
	}

	const { count } = (await res.json()) as { count: number };
	return count;
};

export const getNotifications = async () => {
	const res = await fetch('/api/v1/notifications');
	if (!res.ok) {
		return [];
	}
	return res.json();
};

export const markAllRead = async () => {
	const res = await fetch('/api/v1/notifications/read-all', {
		method: 'PATCH'
	});
	if (!res.ok) {
		const err = await res.json();
		throw new Error(err.error ?? '서버 오류');
	}
};
