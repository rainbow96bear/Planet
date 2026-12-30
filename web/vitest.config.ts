import { defineConfig } from 'vitest/config';

// CI는 UTC로 돌기 때문에 고정하지 않으면 시차 버그를 테스트가 잡지 못한다.
process.env.TZ = 'Asia/Seoul';

export default defineConfig({
	test: { include: ['src/**/*.test.ts'] }
});
