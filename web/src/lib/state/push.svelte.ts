import { browser } from '$app/environment';
import {
	deletePushSubscription,
	getPushSettings,
	savePushSubscription
} from '$lib/api/notification';

// 이 기기에서 푸시 알림을 받을 수 있는 상태
export type PushStatus =
	| 'unknown' // 아직 확인하지 않음
	| 'unavailable' // 서버에 푸시가 설정되지 않음
	| 'unsupported' // 브라우저가 지원하지 않음 (iPhone은 홈 화면에 추가해야 지원한다)
	| 'denied' // 브라우저 설정에서 차단함
	| 'off'
	| 'on';

let status = $state<PushStatus>('unknown');
let publicKey = '';

const supported = () =>
	'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;

// 개발 서버에는 서비스 워커가 없어 ready가 끝나지 않으므로 시간 제한을 둔다.
async function registration(): Promise<ServiceWorkerRegistration | null> {
	const timeout = new Promise<null>((done) => setTimeout(() => done(null), 5000));
	return Promise.race([navigator.serviceWorker.ready, timeout]);
}

async function subscription(): Promise<PushSubscription | null> {
	const current = await navigator.serviceWorker.getRegistration();
	return (await current?.pushManager.getSubscription()) ?? null;
}

async function subscribe(): Promise<PushSubscription> {
	const worker = await registration();
	if (!worker) throw new Error('알림을 켤 수 없습니다. 새로고침한 뒤 다시 시도해 주세요.');
	const options = { userVisibleOnly: true, applicationServerKey: publicKey };
	try {
		return await worker.pushManager.subscribe(options);
	} catch (e) {
		// 서버의 키가 바뀌면 이전 키로 만든 구독을 버리고 다시 만들어야 한다.
		const old = await worker.pushManager.getSubscription();
		if (!old) throw e;
		await old.unsubscribe();
		return worker.pushManager.subscribe(options);
	}
}

export const push = {
	get status() {
		return status;
	},

	// 서버 설정과 이 기기의 상태를 확인한다. 종류별 설정도 함께 돌려준다.
	async load() {
		const { push_public_key, ...settings } = await getPushSettings();
		publicKey = push_public_key;
		if (!publicKey) status = 'unavailable';
		else if (!supported()) status = 'unsupported';
		else if (Notification.permission === 'denied') status = 'denied';
		else status = Notification.permission === 'granted' && (await subscription()) ? 'on' : 'off';
		return settings;
	},

	// 권한 창은 버튼을 누른 직후에만 뜨므로, 이 함수보다 먼저 다른 요청을 기다리면 안 된다.
	async enable() {
		const permission = await Notification.requestPermission();
		if (permission !== 'granted') {
			status = permission === 'denied' ? 'denied' : 'off';
			return;
		}
		await savePushSubscription(await subscribe());
		status = 'on';
	},

	async disable() {
		const current = await subscription();
		if (current) {
			await deletePushSubscription(current.endpoint);
			await current.unsubscribe();
		}
		status = 'off';
	},

	// 앱을 열 때마다 부른다. 로그인한 계정으로 구독을 옮기고, 로그아웃했으면 구독을 끊어
	// 다음에 이 기기를 쓰는 사람에게 이전 계정의 알림이 가지 않게 한다.
	async sync(loggedIn: boolean) {
		if (!browser || !supported()) return;
		try {
			const current = await subscription();
			if (!current) return;
			if (loggedIn) await savePushSubscription(current);
			else await current.unsubscribe();
		} catch (e) {
			console.error('push sync failed', e); // 다음에 열 때 다시 맞춘다
		}
	}
};
