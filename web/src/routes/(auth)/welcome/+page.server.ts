import { getConfig } from '$lib/server/config';
import { invitedBy } from '$lib/server/loginNext';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ fetch, cookies }) => ({
	invitedBy: invitedBy(cookies),
	canUploadImage: (await getConfig(fetch)).canUploadImage
});
