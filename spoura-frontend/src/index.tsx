import { render } from 'preact';
import { LocationProvider, Router, Route, lazy } from 'preact-iso';
import { useEffect, useState } from 'preact/hooks';

import { Header } from './components/Header.jsx';
import { Home } from './pages/Home/index.jsx';
import { Footer } from './components/Footer.js';
import './index.css';
import { AuthWrapper } from './components/Auth.js';
import { user } from './components/types.js';
import { DocumentMeta } from './utils/meta.js';

/*
 * Only the landing page is part of the initial bundle. Every other route is loaded on
 * demand, which keeps the JavaScript needed for the first paint (and the LCP) small.
 * preact-iso's lazy() suspends the Router while the chunk is fetched and keeps the
 * previous route on screen, so navigations never blank the page.
 */
const About = lazy(() => import('./pages/About/index.js').then(m => ({ default: m.About })));
const Contact = lazy(() => import('./pages/Contact/index.js').then(m => ({ default: m.Contact })));
const Privacy = lazy(() => import('./pages/Privacy/index.js').then(m => ({ default: m.Privacy })));
const Terms = lazy(() => import('./pages/Terms/index.js').then(m => ({ default: m.Terms })));
const Payment = lazy(() => import('./pages/Payment/index.js').then(m => ({ default: m.Payment })));
const Cart = lazy(() => import('./pages/Cart/index.js').then(m => ({ default: m.Cart })));
const Profile = lazy(() => import('./pages/Profile/index.js'));
const Checkout = lazy(() => import('./pages/Checkout/index.js').then(m => ({ default: m.Checkout })));
const Collection = lazy(() => import('./pages/Collection/index.js').then(m => ({ default: m.Collection })));
const Brand = lazy(() => import('./pages/Brand/index.js').then(m => ({ default: m.Brand })));
const Product = lazy(() => import('./pages/Product/index.js').then(m => ({ default: m.Product })));
const Shop = lazy(() => import('./pages/Shop/index.js').then(m => ({ default: m.Shop })));
const NotFound = lazy(() => import('./pages/_404.js').then(m => ({ default: m.NotFound })));

export function App() {

	const [user, setUser] = useState<user>({
		ID: null,
		Nickname: null,
		Cart: null,
		Favourites: null,
		Email: null,
		Autocomplete: null
	});
  	const [loading, setLoading] = useState(true);
	useEffect(() => {
		const fetchUser = async () => {
		try {
			const userData = await AuthWrapper();
			if (userData) {
				setUser({
					ID: userData["ID"],
					Nickname: userData["Nickname"],
					Cart: userData["Cart"],
					Favourites: userData["Favourites"],
					Email: userData["Email"],
					Autocomplete: userData["Autocomplete"]
				});
			}
		} catch (error) {
			console.error('Authentication failed:', error);
		} finally {
			setLoading(false);
		}
		};

		fetchUser();
	}, []);
	
	return (
		<LocationProvider>
			<DocumentMeta />
			<Header user={user} setUser={setUser} />
			<main class="min-h-screen">
				<Router>
					<Route path="/" component={Home} />
					<Route path="/about" component={About} />
					<Route path="/contact" component={Contact} />
					<Route path="/privacy" component={Privacy} />
					<Route path="/terms" component={Terms} />
					<Route path="/payment" component={Payment} />
					<Cart path="/cart" user={user} setuser={setUser} />
					<Profile path="/profile" user={user} setuser={setUser} />
					<Checkout path="/checkout" user={user} />
					<Route path="/collection/:slug" component={Collection} />
					<Route path="/brand/:slug" component={Brand} />
					<Product path='/product/:slug' user={user} setUser={setUser} loading={loading} />
					<Route path="/shop" component={Shop} />
					<Route path="*" component={NotFound} />
				</Router>
			</main>
			<Footer />
		</LocationProvider>
	);
}

const root = document.getElementById('app')!;
render(<App />, root);

/*
 * The static shell in index.html is a fixed overlay, so the app paints underneath it
 * without any layout shift. It is only removed once the matched route has actually
 * rendered: on a direct hit to a lazy route (e.g. /shop) nothing is on screen until its
 * chunk arrives, and dropping the shell earlier would leave a blank main element.
 */
const boot = document.getElementById('boot');
if (boot) {
	const removeBoot = () => {
		requestAnimationFrame(() => {
			requestAnimationFrame(() => boot.remove());
		});
	};
	const routeHasContent = () => (root.querySelector('main')?.childElementCount ?? 0) > 0;

	if (routeHasContent()) {
		removeBoot();
	} else {
		const observer = new MutationObserver(() => {
			if (!routeHasContent()) return;
			observer.disconnect();
			removeBoot();
		});
		observer.observe(root, { childList: true, subtree: true });
		// The shell also fades itself out via CSS after 5s as a safety net.
		window.setTimeout(() => observer.disconnect(), 10000);
	}
}
