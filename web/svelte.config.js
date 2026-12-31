import adapter from '@sveltejs/adapter-cloudflare';

/** @type {import('@sveltejs/kit').Config} */
const config = {
	compilerOptions: {
		// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
		runes: ({ filename }) => (filename.split(/[/\\]/).includes('node_modules') ? undefined : true)
	},
	kit: {
		adapter: adapter(),
		// 개발 서버를 꺼도 오프라인 화면이 남아 헷갈리지 않도록 빌드한 결과에서만 쓴다.
		serviceWorker: { register: !process.argv.includes('dev') },
		// 우리 코드가 아닌 스크립트는 실행하지 않고, 다른 사이트가 Planet을 화면에 끼워 넣지 못하게 한다.
		// 인라인 스크립트에는 요청마다 바뀌는 nonce가 붙는다 (app.html의 %sveltekit.nonce%).
		csp: {
			mode: 'nonce',
			directives: {
				'default-src': ['self'],
				'script-src': ['self'],
				'style-src': ['self', 'unsafe-inline'], // Svelte의 style: 지시어가 인라인 스타일을 쓴다
				'img-src': ['self', 'data:', 'blob:', 'https:', 'http://localhost:*'], // 프로필 이미지는 API나 저장소에서 온다
				'connect-src': ['self'],
				'object-src': ['none'],
				'base-uri': ['self'],
				'form-action': ['self'],
				'frame-ancestors': ['none']
			}
		}
	}
};

export default config;
