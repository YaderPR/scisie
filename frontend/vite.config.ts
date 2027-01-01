import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, type ProxyOptions } from 'vite';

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

/**
 * Proxy same-origin hacia Rauthy (`/auth/v1/*`).
 *
 * El login propio llama a la API JSON de Rauthy desde la SPA y las cookies de
 * sesión deben quedar en el origen del frontend. Rauthy valida la cabecera
 * `Origin` contra su URL pública y el navegador la envía en los POST
 * same-origin; se retira en el proxy, igual que hará el reverse proxy de
 * producción.
 */
interface RauthyProxyEvents {
	on: (
		event: 'proxyReq',
		listener: (proxyReq: { removeHeader: (name: string) => void }) => void
	) => void;
}

const rauthyProxy: ProxyOptions = {
	target: 'http://localhost:8100',
	changeOrigin: true,
	configure: (proxy) => {
		(proxy as unknown as RauthyProxyEvents).on('proxyReq', (proxyReq) => {
			proxyReq.removeHeader('origin');
			proxyReq.removeHeader('referer');
		});
	}
};

const proxy: Record<string, string | ProxyOptions> = {
	...apiProxy,
	'/auth/v1': rauthyProxy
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
		proxy
	},
	preview: {
		proxy
	}
});
