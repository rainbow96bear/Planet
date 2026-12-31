import type { Feed } from '$lib/types/feed';
import { request } from './client';
import { after } from './page';

export const FEED_PATHS = { orbit: '/feed', all: '/feed/explore' };

export const getOlderFeeds = (tab: keyof typeof FEED_PATHS, last: Feed) =>
	request<Feed[]>(FEED_PATHS[tab] + after({ created_at: last.created_at, id: last.feed_id }));
