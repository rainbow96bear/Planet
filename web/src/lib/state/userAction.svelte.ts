import { invalidateAll } from '$app/navigation';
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
				error = e instanceof Error ? e.message : '처리에 실패했습니다.';
			} finally {
				busy = false;
			}
		}
	};
}
