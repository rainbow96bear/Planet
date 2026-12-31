import { error } from '@sveltejs/kit';
import { refOfBody, type ErrorRef } from '$lib/utils/errorRef';

export const refOf = async (res: Response): Promise<ErrorRef | undefined> =>
	refOfBody(await res.json().catch(() => null));

// API가 실패했을 때 번호가 있는 오류 화면을 보여준다.
export async function failLoad(res: Response, message: string): Promise<never> {
	error(502, { message, ref: await refOf(res) });
}
