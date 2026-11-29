import { defineConfig, type Plugin } from 'vite';
import preact from '@preact/preset-vite';

/**
 * Inline the single global stylesheet into index.html.
 *
 * The stylesheet is small and needed for the first paint, so shipping it inside the
 * document removes a render-blocking round-trip from the critical path.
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

					html = html.replace(link, `<style>${String(output.source)}</style>`);
					// The stylesheet now lives in the document; drop the unused asset from the build.
					delete ctx.bundle[fileName];
				}

				return html;
			},
		},
	};
}

// https://vitejs.dev/config/
export default defineConfig({
	plugins: [preact(), inlineCss()],
	build: {
		// All target browsers support ES2020, and skipping legacy transforms keeps the bundle small.
		target: 'es2020',
		cssMinify: true,
		reportCompressedSize: false,
	},
});
