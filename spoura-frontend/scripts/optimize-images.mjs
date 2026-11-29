/**
 * Regenerates the responsive image variants in `src/assets/generated`.
 *
 * Run with `npm run images` after changing a source asset. Output is committed, so
 * production builds never need sharp.
 */
import { mkdir } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import sharp from 'sharp';

const here = path.dirname(fileURLToPath(import.meta.url));
const assets = path.join(here, '..', 'src', 'assets');
const out = path.join(assets, 'generated');
const publicDir = path.join(here, '..', 'public');

const WEBP = { quality: 72, effort: 5 };
const AVIF = { quality: 50, effort: 4 };

async function responsive({ source, name, widths, avif = false, fit = 'cover', ratio }) {
	await mkdir(out, { recursive: true });
	const image = sharp(path.join(assets, source), { failOn: 'none' });

	for (const width of widths) {
		let pipeline = image.clone().resize({
			width,
			height: ratio ? Math.round(width / ratio) : undefined,
			fit,
			withoutEnlargement: true,
		});

		await pipeline.clone().webp(WEBP).toFile(path.join(out, `${name}-${width}.webp`));
		if (avif) {
			await pipeline.clone().avif(AVIF).toFile(path.join(out, `${name}-${width}.avif`));
		}
	}
}

await responsive({
	source: 'home_banner.jpg',
	name: 'hero',
	widths: [640, 960, 1280, 1920],
	avif: true,
});

await responsive({ source: 'brands.png', name: 'brands', widths: [384] });

await responsive({ source: 'allshoes.webp', name: 'about-hero', widths: [448, 896] });

await responsive({ source: 'banner-right-image.png', name: 'profile-banner', widths: [384], fit: 'inside' });

// Local stand-ins for the four hot-linked brand photos on the home page.
await responsive({ source: 'puma_adidas_nike.webp', name: 'brand-nike', widths: [800], ratio: 1 });
await responsive({ source: 'Asics_GT-Xpress_Mens.jpg', name: 'brand-adidas', widths: [800], ratio: 1 });
await responsive({ source: 'kids_nav.png', name: 'brand-puma', widths: [800], ratio: 1 });
await responsive({ source: 'Nike_ReactInfinityFlyknit3_Mens.webp', name: 'brand-under-armour', widths: [800], ratio: 1 });

// Local replacements for the two Unsplash editorial photos.
await responsive({ source: 'adidas_supernova2_womens.webp', name: 'editorial-new-arrivals', widths: [800], ratio: 16 / 9 });
await responsive({ source: 'womens_nav.png', name: 'editorial-best-sellers', widths: [800], ratio: 16 / 9 });

// Favicons belong in public/ so they are served without a hashed filename.
await mkdir(publicDir, { recursive: true });
const icon = sharp(path.join(assets, 'favicon.png'));
await icon.clone().resize(32, 32).png({ compressionLevel: 9 }).toFile(path.join(publicDir, 'favicon-32.png'));
await icon.clone().resize(180, 180).png({ compressionLevel: 9 }).toFile(path.join(publicDir, 'apple-touch-icon.png'));

console.log('Generated responsive images in', path.relative(process.cwd(), out));
