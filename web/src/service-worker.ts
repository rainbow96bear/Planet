/// <reference types="@sveltejs/kit" />
/// <reference no-default-lib="true"/>
/// <reference lib="esnext" />
/// <reference lib="webworker" />

import { build, files, version } from '$service-worker';
import offlinePage from './offline.html?raw';

const sw = self as unknown as ServiceWorkerGlobalScope;

// 화면을 그리는 정적 파일만 저장한다. 일정, 프로필 같은 응답은 기기에 남기지 않는다.
const CACHE = `planet-${version}`;
const ASSETS = [...build, ...files.filter((f) => !['/robots.txt', '/og.png'].includes(f))];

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

// 내용은 api의 PushMessage가 정한다.
sw.addEventListener('push', (event) => {
	const { title, body, url, tag } = event.data?.json() ?? {};
	event.waitUntil(
		sw.registration.showNotification(title ?? 'Planet', {
			body,
			tag,
			icon: '/icons/icon-192.png',
			badge: '/icons/badge-96.png',
			data: { url }
		})
	);
});

sw.addEventListener('notificationclick', (event) => {
	event.notification.close();
	const url = new URL(event.notification.data?.url ?? '/', sw.location.origin).href;
	event.waitUntil(
		(async () => {
			// 이미 열려 있으면 그 창을 쓴다.
			const [open] = await sw.clients.matchAll({ type: 'window' });
			if (!open) return sw.clients.openWindow(url);
			await open.focus();
			return open.navigate(url);
		})()
	);
});
