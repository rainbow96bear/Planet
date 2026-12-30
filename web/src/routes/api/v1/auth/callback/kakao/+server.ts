import type { RequestHandler } from '@sveltejs/kit';
import { handleOAuthCallback } from '$lib/server/oauth';

export const GET: RequestHandler = (event) => handleOAuthCallback(event, 'kakao');
