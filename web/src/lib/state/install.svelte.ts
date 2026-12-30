import { browser } from '$app/environment';
import { installWay } from '$lib/utils/install';

// Chrome 계열에만 있어 TypeScript 기본 타입에 없다.
interface InstallPromptEvent extends Event {
	prompt(): Promise<{ outcome: 'accepted' | 'dismissed' }>;
}
declare global {
	interface Window {
		installPrompt?: InstallPromptEvent;
	}
}

const KEY = 'planet:install';
type Suggestion = 'ready' | 'dismissed' | null;

// 저장소를 막아 둔 브라우저에서는 이번 방문 동안만 기억한다.
function load(): Suggestion {
	try {
		return localStorage.getItem(KEY) as Suggestion;
	} catch {
		return null;
	}
}

const isInstalled = () =>
	matchMedia('(display-mode: standalone)').matches ||
	(navigator as { standalone?: boolean }).standalone === true;

let prompt = $state.raw(browser ? (window.installPrompt ?? null) : null);
let installed = $state(browser && isInstalled());
let suggestion = $state<Suggestion>(browser ? load() : null);

if (browser) {
	window.addEventListener('beforeinstallprompt', () => (prompt = window.installPrompt ?? null));
	window.addEventListener('appinstalled', () => (installed = true));
}

function save(next: Suggestion) {
	suggestion = next;
	try {
		if (next) localStorage.setItem(KEY, next);
	} catch {
		// 저장하지 못해도 설치에는 문제가 없다.
	}
}

export const install = {
	// 이미 설치했거나 설치할 수 없는 환경이면 null
	get way() {
		if (!browser || installed) return null;
		return installWay(navigator.userAgent, navigator.maxTouchPoints, prompt !== null);
	},
	// 홈에서 먼저 권할지. 이미 설치했는지 알 수 없는 환경('menu')에서는 권하지 않는다.
	get suggested() {
		return suggestion === 'ready' && this.way !== null && this.way !== 'menu';
	},
	// 일정을 등록해 본 사용자에게만 권한다. 한 번 닫으면 다시 권하지 않는다.
	markReady() {
		if (suggestion === null) save('ready');
	},
	dismiss() {
		save('dismissed');
	},
	async showPrompt() {
		if (!prompt) return;
		const event = prompt;
		prompt = null; // 한 번만 쓸 수 있는 이벤트다
		window.installPrompt = undefined;
		const { outcome } = await event.prompt();
		if (outcome === 'accepted') installed = true;
		else save('dismissed');
	}
};
