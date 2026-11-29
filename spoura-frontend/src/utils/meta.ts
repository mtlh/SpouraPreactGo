import { useEffect } from 'preact/hooks';
import { useLocation } from 'preact-iso';

/**
 * Keeps the document title, description and canonical URL in sync with the route.
 *
 * The HTML in index.html carries the landing page's metadata for crawlers; this keeps
 * client-side navigations (and the history entries they create) accurate too.
 */
const SITE = 'https://spoura-frontend.vercel.app';

const PAGES: Record<string, { title: string; description: string }> = {
	'/': {
		title: 'Spoura — Shoes from the biggest brands',
		description: 'Shop men’s, women’s and kids’ shoes from Nike, Adidas, Puma and Under Armour at Spoura.',
	},
	'/shop': {
		title: 'Shop all shoes | Spoura',
		description: 'Browse every pair of shoes in the Spoura collection, filtered by category, price and brand.',
	},
	'/about': {
		title: 'About Spoura',
		description: 'Since 2010 Spoura has been making comfortable, well-designed footwear with responsibly sourced materials.',
	},
	'/contact': {
		title: 'Contact Spoura',
		description: 'Questions about an order or a product? Get in touch with the Spoura team.',
	},
	'/privacy': {
		title: 'Privacy policy | Spoura',
		description: 'How Spoura collects, uses and protects your personal data.',
	},
	'/terms': {
		title: 'Terms of service | Spoura',
		description: 'The terms that apply when you shop with Spoura.',
	},
	'/cart': {
		title: 'Your cart | Spoura',
		description: 'Review the shoes in your Spoura cart and continue to checkout.',
	},
	'/checkout': {
		title: 'Checkout | Spoura',
		description: 'Complete your Spoura order securely.',
	},
	'/profile': {
		title: 'Your account | Spoura',
		description: 'Manage your Spoura account, favourites and order history.',
	},
};

function setMeta(attribute: 'name' | 'property', key: string, content: string) {
	let tag = document.head.querySelector<HTMLMetaElement>(`meta[${attribute}="${key}"]`);
	if (!tag) {
		tag = document.createElement('meta');
		tag.setAttribute(attribute, key);
		document.head.appendChild(tag);
	}
	tag.content = content;
}

function setCanonical(url: string) {
	let tag = document.head.querySelector<HTMLLinkElement>('link[rel="canonical"]');
	if (!tag) {
		tag = document.createElement('link');
		tag.rel = 'canonical';
		document.head.appendChild(tag);
	}
	tag.href = url;
}

export function DocumentMeta() {
	const { path } = useLocation();

	useEffect(() => {
		const page = PAGES[path];
		const title = page ? page.title : 'Spoura';
		const description = page
			? page.description
			: 'Spoura eccomerce, the best place to shop for shoes of all shapes and sizes by the biggest brands.';

		document.title = title;
		setMeta('name', 'description', description);
		setMeta('property', 'og:title', title);
		setMeta('property', 'og:description', description);
		setMeta('property', 'og:url', SITE + (path === '/' ? '/' : path));
		setCanonical(SITE + (path === '/' ? '/' : path));
	}, [path]);

	return null;
}
