import { defineConfig, loadEnv, type Plugin } from 'vite';
import preact from '@preact/preset-vite';

/**
 * Inline the single global stylesheet into index.html.
 *
 * The stylesheet is small and needed for the first paint, so shipping it inside the
 * document removes a render-blocking round-trip from the critical path. The trade-off is
 * that it is no longer cached as a hashed asset across visits.
 */
function inlineCss(): Plugin {
	return {
		name: 'spoura-inline-css',
		apply: 'build',
		enforce: 'post',
		transformIndexHtml: {
			order: 'post',
			handler(html, ctx) {
				if (!ctx.bundle) return html;

				for (const [fileName, output] of Object.entries(ctx.bundle)) {
					if (output.type !== 'asset' || !fileName.endsWith('.css')) continue;

					const link = new RegExp(
						`<link[^>]+href="[^"]*${fileName.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}"[^>]*>`
					);
					if (!link.test(html)) continue;

					// A replacer function, so `$&`/`` $` `` inside minified CSS is not treated
					// as a replacement pattern.
					html = html.replace(link, () => `<style>${String(output.source)}</style>`);
					// The stylesheet now lives in the document; drop the unused asset from the build.
					delete ctx.bundle[fileName];
				}

				return html;
			},
		},
	};
}

/**
 * Point the static preconnect/dns-prefetch hints at the API origin the app will actually
 * call when `VITE_API_BASE_URL` is set at build time.
 */
function apiOriginHint(origin: string | null): Plugin {
	return {
		name: 'spoura-api-origin',
		transformIndexHtml(html) {
			return origin ? html.replaceAll('https://spoura-go-api.vercel.app', origin) : html;
		},
	};
}

function resolveApiOrigin(env: Record<string, string>): string | null {
	const configured = env.VITE_API_BASE_URL;
	if (!configured) return null;
	try {
		return new URL(configured).origin;
	} catch {
		// Relative values (e.g. a same-origin `/api` proxy) need no extra origin hint.
		return null;
	}
}

// https://vitejs.dev/config/
export default defineConfig(({ mode }) => {
	const env = loadEnv(mode, process.cwd(), '');

	return {
		plugins: [preact(), inlineCss(), apiOriginHint(resolveApiOrigin(env))],
		build: {
			// All target browsers support ES2020, and skipping legacy transforms keeps the bundle small.
			target: 'es2020',
			cssMinify: true,
			reportCompressedSize: false,
		},
	};
});
