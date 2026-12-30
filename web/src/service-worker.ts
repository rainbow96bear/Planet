/// <reference types="@sveltejs/kit" />
/// <reference no-default-lib="true"/>
/// <reference lib="esnext" />
/// <reference lib="webworker" />

import { build, files, version } from '$service-worker';
import offlinePage from './offline.html?raw';

const sw = self as unknown as ServiceWorkerGlobalScope;

// 화면을 그리는 정적 파일만 저장한다. 일정, 프로필 같은 응답은 기기에 남기지 않는다.
const CACHE = `planet-${version}`;
const ASSETS = [...build, ...files.filter((f) => f !== '/robots.txt')];

sw.addEventListener('install', (event) => {
	event.waitUntil(caches.open(CACHE).then((cache) => cache.addAll(ASSETS)));
});

sw.addEventListener('activate', (event) => {
	event.waitUntil(
		caches
			.keys()
			.then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
	);
});

sw.addEventListener('fetch', (event) => {
	const { request } = event;
	const { origin, pathname } = new URL(request.url);
	if (request.method !== 'GET' || origin !== sw.location.origin) return;

	if (ASSETS.includes(pathname)) {
		event.respondWith(
			caches
				.open(CACHE)
				.then((cache) => cache.match(pathname))
				.then((cached) => cached ?? fetch(request))
		);
		return;
	}

	// 로그인 이동(/auth)은 다른 사이트를 오가므로 브라우저에 그대로 맡긴다.
	if (request.mode === 'navigate' && !pathname.startsWith('/auth/')) {
		event.respondWith(
			fetch(request).catch(
				() => new Response(offlinePage, { headers: { 'Content-Type': 'text/html; charset=utf-8' } })
			)
		);
	}
});
