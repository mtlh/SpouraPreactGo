import { useEffect } from 'preact/hooks';
import { useLocation } from 'preact-iso';

/**
 * Keeps the document title, description and canonical URL in sync with the route.
 *
 * The HTML in index.html carries the landing page's metadata for crawlers; this keeps
 * client-side navigations (and the history entries they create) accurate too.
 */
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
		description: 'Spoura designs comfortable, well-made footwear and works with responsibly sourced materials.',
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
	'/payment': {
		title: 'Payment | Spoura',
		description: 'Your Spoura payment status.',
	},
	'/profile': {
		title: 'Your account | Spoura',
		description: 'Manage your Spoura account, favourites and order history.',
	},
};

const FALLBACK_DESCRIPTION =
	'Spoura ecommerce, the best place to shop for shoes of all shapes and sizes by the biggest brands.';

/** Pages whose URL carries the subject, e.g. /brand/nike or /product/puma-mb02-roty. */
function dynamicPage(path: string): { title: string; description: string } | null {
	const [, section, slug] = path.split('/');
	if (!slug) return null;

	const name = decodeURIComponent(slug)
		.replace(/-/g, ' ')
		.replace(/\b\w/g, (c) => c.toUpperCase());

	if (section === 'brand') {
		return {
			title: `${name} shoes | Spoura`,
			description: `Shop ${name} shoes at Spoura, with free delivery over £50.`,
		};
	}
	if (section === 'collection') {
		return {
			title: `${name} collection | Spoura`,
			description: `Browse the ${name} collection at Spoura.`,
		};
	}
	if (section === 'product') {
		return {
			title: `${name} | Spoura`,
			description: `Buy the ${name} at Spoura. Free delivery over £50 and 30-day returns.`,
		};
	}
	return null;
}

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
		const page = PAGES[path] ?? dynamicPage(path);
		const title = page ? page.title : 'Spoura';
		const description = page ? page.description : FALLBACK_DESCRIPTION;
		const canonical = location.origin + (path === '/' ? '/' : path);

		document.title = title;
		setMeta('name', 'description', description);
		setMeta('property', 'og:title', title);
		setMeta('property', 'og:description', description);
		setMeta('property', 'og:url', canonical);
		setCanonical(canonical);
	}, [path]);

	return null;
}
