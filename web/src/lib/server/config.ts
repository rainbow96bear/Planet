import { callApi } from './api';

// 새 프로필 사진을 받는지 API에 묻는다. 확인하지 못하면 올렸다가 실패하지 않도록 받지 않는 것으로 본다.
export async function canUploadImage(fetchFn: typeof fetch): Promise<boolean> {
	const res = await callApi(fetchFn, '/config').catch(() => null);
	return res?.ok ? (await res.json()).profile_image_upload === true : false;
}
