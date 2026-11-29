/**
 * Regenerates the responsive image variants in `src/assets/generated` plus the public
 * icons/OG image.
 *
 * Run with `npm run images` after changing a source asset. Output is committed, so
 * production builds never need sharp.
 */
import { mkdir, rm } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import sharp from 'sharp';

const here = path.dirname(fileURLToPath(import.meta.url));
const assets = path.join(here, '..', 'src', 'assets');
const out = path.join(assets, 'generated');
const publicDir = path.join(here, '..', 'public');

const WEBP = { quality: 72, effort: 5 };
const AVIF = { quality: 50, effort: 4 };

// Start from a clean slate so retired widths cannot keep shipping.
await rm(out, { recursive: true, force: true });
await mkdir(out, { recursive: true });
await mkdir(publicDir, { recursive: true });

async function responsive({ source, name, widths, avif = false, fit = 'cover', ratio }) {
	const image = sharp(path.join(assets, source), { failOn: 'none' });

	for (const width of widths) {
		const pipeline = image.clone().resize({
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

// JPEG fallback for browsers that support <picture> but not AVIF/WebP. It is only
// fetched when neither <source> matches.
await sharp(path.join(assets, 'home_banner.jpg'))
	.resize({ width: 960 })
	.jpeg({ quality: 72, mozjpeg: true })
	.toFile(path.join(out, 'hero-960.jpg'));

await responsive({ source: 'brands.png', name: 'brands', widths: [384] });

await responsive({ source: 'allshoes.webp', name: 'about-hero', widths: [448, 896] });

await responsive({ source: 'banner-right-image.png', name: 'profile-banner', widths: [384], fit: 'inside' });

// Local stand-ins for the four hot-linked brand photos on the home page, using a real
// product from each brand.
await responsive({ source: 'Nike_ReactInfinityFlyknit3_Mens.webp', name: 'brand-nike', widths: [520], ratio: 1 });
await responsive({ source: 'adidas_supernova2_womens.webp', name: 'brand-adidas', widths: [520], ratio: 1 });
await responsive({ source: 'puma-mb02.png', name: 'brand-puma', widths: [520], ratio: 1 });
await responsive({ source: 'under-armour-curry.png', name: 'brand-under-armour', widths: [520], ratio: 1 });

// Local replacements for the two Unsplash editorial photos, cropped to 16:9 at the
// source resolution (620x349) so the declared dimensions are exact.
await responsive({ source: 'adidas_supernova2_womens.webp', name: 'editorial-new-arrivals', widths: [620], ratio: 16 / 9 });
await responsive({ source: 'womens_nav.png', name: 'editorial-best-sellers', widths: [620], ratio: 16 / 9 });

// Favicons and the social preview belong in public/ so they are served unhashed.
const icon = sharp(path.join(assets, 'favicon.png'));
await icon.clone().resize(32, 32).png({ compressionLevel: 9 }).toFile(path.join(publicDir, 'favicon-32.png'));
await icon.clone().resize(180, 180).png({ compressionLevel: 9 }).toFile(path.join(publicDir, 'apple-touch-icon.png'));

await sharp(path.join(assets, 'home_banner.jpg'))
	.resize({ width: 1200, height: 630, fit: 'cover' })
	.jpeg({ quality: 78, mozjpeg: true })
	.toFile(path.join(publicDir, 'og-image.jpg'));

console.log('Generated responsive images in', path.relative(process.cwd(), out));
