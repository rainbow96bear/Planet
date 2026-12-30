import type { HandleClientError } from '@sveltejs/kit';

// 화면을 옮기다 실패했을 때 ErrorView에 보여줄 문구
export const handleError: HandleClientError = ({ error, status, message }) => {
	if (status === 404) return { message };
	console.error(error);
	return {
		message: navigator.onLine
			? '잠시 후 다시 시도해 주세요.'
			: '인터넷에 연결되지 않았습니다. 연결을 확인하고 다시 시도해 주세요.'
	};
};
