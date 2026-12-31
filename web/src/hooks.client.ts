import type { HandleClientError } from '@sveltejs/kit';
import { reportError } from '$lib/api/report';
import { WEB } from '$lib/utils/errorRef';

// 화면을 옮기거나 그리다 실패했을 때 ErrorView에 보여줄 문구와 번호
export const handleError: HandleClientError = ({ error, status, message }) => {
	if (status === 404) return { message };
	console.error(error);
	return {
		message: navigator.onLine
			? '잠시 후 다시 시도해 주세요.'
			: '인터넷에 연결되지 않았습니다. 연결을 확인하고 다시 시도해 주세요.',
		ref: reportError(error)
	};
};

// 버튼을 눌렀을 때처럼 SvelteKit 밖에서 난 오류. 화면에는 아무 표시가 없어 서버에만 알린다.
addEventListener('error', (e) => reportError(e.error ?? e.message, WEB.uncaught));
addEventListener('unhandledrejection', (e) => reportError(e.reason, WEB.uncaught));
