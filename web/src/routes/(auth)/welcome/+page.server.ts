import { canUploadImage } from '$lib/server/config';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ fetch }) => ({
	canUploadImage: await canUploadImage(fetch)
});
