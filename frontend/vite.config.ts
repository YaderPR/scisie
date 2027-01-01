import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

const apiProxy = {
	'/api/authz': {
		target: 'http://localhost:8101',
		changeOrigin: true,
		rewrite: (path: string) => path.replace(/^\/api\/authz/, '')
	},
	'/api/core': {
		target: 'http://localhost:8102',
		changeOrigin: true,
		rewrite: (path: string) => path.replace(/^\/api\/core/, '')
	},
	'/api/comm': {
		target: 'http://localhost:8103',
		changeOrigin: true,
		rewrite: (path: string) => path.replace(/^\/api\/comm/, '')
	}
};

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter({ fallback: 'index.html' })
		})
	],
	server: {
		proxy: apiProxy
	},
	preview: {
		proxy: apiProxy
	}
});
