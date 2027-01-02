// 로그인한 뒤 돌아갈 수 있는 주소. 다른 사이트로 보내는 데 악용되지 않도록 일정과 초대 페이지만 허용한다.
const RETURNABLE = /^\/(events\/[0-9a-f-]{36}|invite\/\w{4,20})$/;

export const isReturnable = (path: string | null | undefined): path is string =>
	!!path && RETURNABLE.test(path);

// 초대 링크로 왔으면 초대한 사람의 아이디
export const inviterOf = (next: string | null | undefined): string | undefined =>
	isReturnable(next) ? next.match(/^\/invite\/(.+)$/)?.[1] : undefined;

// 현재 주소가 일정 페이지면 로그인한 뒤 그 일정으로 돌아온다.
export const loginPath = (current: string) =>
	'/login' + (isReturnable(current) ? `?next=${encodeURIComponent(current)}` : '');
