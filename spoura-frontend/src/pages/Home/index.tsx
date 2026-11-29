import { useEffect, useState } from "preact/hooks";
import ProductReusable from "../../components/Product";
import { ErrorFallback, ProductCardSkeleton } from "../../components/Skeleton";
import { API_ENDPOINTS } from "../../utils/api";
import {
	hero,
	brandsImg,
	brandNike,
	brandAdidas,
	brandPuma,
	brandUnderArmour,
	editorialNewArrivals,
	editorialBestSellers,
} from "../../utils/images";

const FeaturedDataComponent = () => {
	const [featuredData, setFeaturedData] = useState<any[] | null>(null);
	const [error, setError] = useState<string | null>(null);

	useEffect(() => {
	  fetch(API_ENDPOINTS.featured)
		.then(response => {
		  if (!response.ok) {
			throw new Error('Network response was not ok');
		  }
		  return response.json();
		})
		.then(data => {
		  setFeaturedData(data);
		})
		.catch(err => {
		  setError(err.message);
		});
	}, []);

	if (error) {
	  return <ErrorFallback message={error} />;
	}

	if (featuredData === null) {
	  return (
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6 max-w-5xl mx-auto px-4">
		  <ProductCardSkeleton />
		  <ProductCardSkeleton />
		  <ProductCardSkeleton />
		</div>
	  );
	}

	return (
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6 max-w-5xl mx-auto px-4">
			{featuredData.map((product: any) => (
				<ProductReusable key={product.id} product={product} />
			))}
		</div>
	);
  };

export function Home() {
	return (
		<>
			{/* Hero Section */}
			<div class="hero relative overflow-hidden bg-gray-900 min-h-[calc(100svh-4rem)]">
				{/*
					A real <picture> (instead of a CSS background) is discoverable by the preload
					scanner, can be given high fetch priority, and lets the browser pick a
					viewport-appropriate AVIF/WebP instead of downloading a 1920px JPEG.
					It is decorative: the heading next to it carries the meaning.
				*/}
				<picture>
					<source type="image/avif" srcset={hero.avifSrcSet} sizes="100vw" />
					<source type="image/webp" srcset={hero.webpSrcSet} sizes="100vw" />
					<img
						src={hero.fallback}
						srcset={hero.webpSrcSet}
						sizes="100vw"
						alt=""
						width={1920}
						height={1280}
						fetchpriority="high"
						decoding="async"
						class="absolute inset-0 w-full h-full object-cover"
					/>
				</picture>
				<div class="hero-content relative grid grid-cols-1 md:grid-cols-2 lg:flex-row-reverse">
					<div class="p-10 ml-2 rounded-3xl bg-white/2 backdrop-blur-md border border-white/20 relative flex flex-col justify-between min-h-[400px]">
						<div>
							<h1 class="mb-5 text-5xl font-bold">Welcome to <em class="font-extrabold text-transparent text-7xl md:text-9xl bg-clip-text bg-gradient-to-r from-blue-500 to-blue-900">SPOURA</em></h1>
							<p class="mb-5 text-3xl">Selling the best shoes by the biggest brands since 2013.</p>
						</div>
						<div class="flex items-center justify-between">
							<img class="w-48 h-auto opacity-80 hover:opacity-100 transition-opacity" src={brandsImg} width={384} height={73} alt="Puma Adidas Nike" decoding="async" />
							<a class="btn bg-gradient-to-r from-blue-500 to-blue-900 border-0 rounded-lg hover:scale-110 text-white" href="/shop">All Products</a>
						</div>
					</div>
					<div />
				</div>
			</div>

			{/* Featured Section */}
			<div class="py-16 bg-gradient-to-b from-gray-50 to-white">
				<div class="max-w-7xl mx-auto px-4">
					<div class="text-center mb-10">
						<h2 class="text-4xl md:text-5xl font-bold text-transparent bg-clip-text bg-gradient-to-r from-blue-500 to-blue-900 mb-3">
							Featured
						</h2>
						<p class="text-gray-500">Handpicked just for you</p>
					</div>
					<FeaturedDataComponent />
				</div>
			</div>

			{/* Brands Section */}
			<div class="grid grid-cols-2 items-center w-full h-full text-center justify-center p-4">
				<a href="/brand/nike">
					<div class="card-zoom h-[500px]">
						<img class="card-zoom-image object-cover" src={brandNike} alt="" width={800} height={800} loading="lazy" decoding="async" />
						<h1 class="card-zoom-text">NIKE</h1>
					</div>
				</a>
				<a href="/brand/adidas">
					<div class="card-zoom h-[500px]">
						<img class="card-zoom-image object-cover" src={brandAdidas} alt="" width={800} height={800} loading="lazy" decoding="async" />
						<h1 class="card-zoom-text">ADIDAS</h1>
					</div>
				</a>
				<a href="/brand/puma">
					<div class="card-zoom h-[500px]">
						<img class="card-zoom-image object-cover" src={brandPuma} alt="" width={800} height={800} loading="lazy" decoding="async" />
						<h1 class="card-zoom-text">PUMA</h1>
					</div>
				</a>
				<a href="/brand/under-armour">
					<div class="card-zoom h-[500px]">
						<img class="card-zoom-image object-cover" src={brandUnderArmour} alt="" width={800} height={800} loading="lazy" decoding="async" />
						<h1 class="card-zoom-text">UNDER ARMOUR</h1>
					</div>
				</a>
			</div>

			{/* New Arrivals - Text left, Image right */}
			<div class="py-20 bg-white">
				<div class="max-w-7xl mx-auto px-4">
					<div class="flex flex-col lg:flex-row gap-8 items-center">
						{/* Text Side - Left (order-1 on desktop) */}
						<div class="flex-1 text-center lg:text-left w-full lg:order-1">
							<h2 class="text-4xl md:text-6xl font-bold text-transparent bg-clip-text bg-gradient-to-r from-blue-500 to-blue-900 mb-4">
								New Arrivals
							</h2>
							<p class="text-gray-500 text-lg mb-6">Fresh styles just dropped. Be the first to rock the latest drops.</p>
							<a href="/shop" class="inline-block bg-gradient-to-r from-blue-500 to-blue-900 text-white px-8 py-3 rounded-lg font-bold text-lg hover:opacity-90 transition-opacity">
								Shop Now
							</a>
						</div>
						{/* Image Side - Right (order-2 on desktop) */}
						<div class="flex-1 w-full relative rounded-3xl overflow-hidden h-80 md:h-96 shadow-2xl transform hover:scale-[1.02] transition-transform duration-300 lg:order-2">
							<img src={editorialNewArrivals} alt="New season running shoes" width={800} height={450} loading="lazy" decoding="async" class="absolute inset-0 w-full h-full object-cover" />
							<div class="absolute inset-0 bg-gradient-to-t from-black/70 via-black/20 to-transparent"></div>
							<div class="absolute bottom-6 right-6">
								<span class="inline-block bg-white/90 text-gray-900 px-4 py-2 rounded-lg font-bold text-sm">Just Dropped</span>
							</div>
						</div>
					</div>
				</div>
			</div>

			{/* Best Sellers - Image left, Text right */}
			<div class="py-20 bg-gradient-to-b from-gray-50 to-blue-50">
				<div class="max-w-7xl mx-auto px-4">
					<div class="flex flex-col lg:flex-row gap-8 items-center">
						{/* Image Side - Left (order-1 on desktop) - swapped position */}
						<div class="flex-1 w-full relative rounded-3xl overflow-hidden h-80 md:h-96 shadow-2xl transform hover:scale-[1.02] transition-transform duration-300 lg:order-1">
							<img src={editorialBestSellers} alt="Best selling trainers" width={800} height={450} loading="lazy" decoding="async" class="absolute inset-0 w-full h-full object-cover" />
							<div class="absolute inset-0 bg-gradient-to-b from-black/50 via-transparent to-transparent"></div>
							<div class="absolute top-6 left-6">
								<span class="inline-block bg-blue-600 text-white px-4 py-2 rounded-lg font-bold text-sm">#1 Seller</span>
							</div>
						</div>
						{/* Text Side - Right (order-2 on desktop) */}
						<div class="flex-1 text-center lg:text-right w-full lg:order-2">
							<h2 class="text-4xl md:text-6xl font-bold text-transparent bg-clip-text bg-gradient-to-r from-blue-500 to-blue-900 mb-4">
								Best Sellers
							</h2>
							<p class="text-gray-500 text-lg mb-6">The most popular picks from our customers.</p>
							<a href="/shop" class="inline-block bg-gradient-to-r from-blue-500 to-blue-900 text-white px-8 py-3 rounded-lg font-bold text-lg hover:opacity-90 transition-opacity">
								Shop Now
							</a>
						</div>
					</div>
				</div>
			</div>
		</>
	);
}
