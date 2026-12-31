// 화면을 옮겨도 남는 짧은 완료 메시지. 고쳐야 하는 오류는 토스트 대신 그 자리에 보여준다.
const DURATION_MS = 3000;

let message = $state('');
let timer: ReturnType<typeof setTimeout>;

export const toast = {
	get message() {
		return message;
	},
	show(text: string) {
		clearTimeout(timer);
		message = text;
		timer = setTimeout(() => (message = ''), DURATION_MS);
	}
};
