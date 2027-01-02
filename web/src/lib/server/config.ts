import type { TestAccount } from '$lib/types/auth';
import { callApi } from './api';

type Config = {
	canUploadImage: boolean;
	testAccounts: TestAccount[]; // 로컬에서 TEST_DATA를 켰을 때만 있다
};

// 서버 설정에 따라 화면이 달라지는 것을 API에 묻는다. 확인하지 못하면 모두 꺼진 것으로 본다.
export async function getConfig(fetchFn: typeof fetch): Promise<Config> {
	const res = await callApi(fetchFn, '/config');
	const body = res.ok ? await res.json() : {};
	return {
		canUploadImage: body.profile_image_upload === true,
		testAccounts: body.test_accounts ?? []
	};
}
