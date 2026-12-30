import type { RequestHandler } from './$types';
import { handleOAuthCallback } from '$lib/server/oauth';

export const GET: RequestHandler = (event) => handleOAuthCallback(event, event.params.provider);
