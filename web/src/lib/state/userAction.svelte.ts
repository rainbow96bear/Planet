import { invalidateAll } from '$app/navigation';
import { errorText } from '$lib/api/client';
import { toast } from './toast.svelte';

// 사람 목록에서 버튼을 눌렀을 때의 공통 처리: 중복 클릭 방지, 목록 갱신, 결과 안내.
export function createUserAction() {
	let busy = $state(false);
	let error = $state('');

	return {
		get busy() {
			return busy;
		},
		get error() {
			return error;
		},
		async run(action: () => Promise<void>, done: string) {
			if (busy) return;
			busy = true;
			error = '';
			try {
				await action();
				await invalidateAll();
				toast.show(done);
			} catch (e) {
				error = errorText(e, '처리하지 못했습니다. 잠시 후 다시 시도해 주세요.');
			} finally {
				busy = false;
			}
		}
	};
}
