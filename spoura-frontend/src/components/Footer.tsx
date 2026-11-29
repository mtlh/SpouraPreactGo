export function Footer () {
    return (
        <footer class="bg-gradient-to-r from-blue-700 to-blue-900 text-white">
            {/* Main Footer Content */}
            <div class="max-w-7xl mx-auto px-4 py-12">
                <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-6">
                    {/* Brand Section - Now spans 2 columns */}
                    <div class="lg:col-span-2">
                        <a class="text-4xl font-extrabold tracking-tight hover:opacity-80 transition-opacity" href="/">
                            <span class="text-transparent bg-clip-text bg-white">SPOURA</span>
                        </a>
                        <p class="mt-4 text-blue-50 text-sm leading-relaxed max-w-sm">
                            Selling the best shoes by the biggest brands since 2013.
                        </p>
                        <div class="mt-6 flex gap-4">
                            <a href="https://github.com/mtlh" target="_blank" rel="noreferrer" aria-label="Spoura on GitHub" class="btn btn-circle btn-ghost btn-sm hover:bg-white/20">
                                <svg aria-hidden="true" xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="currentColor" viewBox="0 0 24 24">
                                    <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
                                </svg>
                            </a>
                            <a href="https://www.linkedin.com/in/mtlh/" target="_blank" rel="noreferrer" aria-label="Matthew Harvey on LinkedIn" class="btn btn-circle btn-ghost btn-sm hover:bg-white/20">
                                <svg aria-hidden="true" xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="currentColor" viewBox="0 0 24 24">
                                    <path d="M19 0h-14c-2.761 0-5 2.239-5 5v14c0 2.761 2.239 5 5 5h14c2.762 0 5-2.239 5-5v-14c0-2.761-2.238-5-5-5zm-11 19h-3v-11h3v11zm-1.5-12.268c-.966 0-1.75-.79-1.75-1.764s.784-1.764 1.75-1.764 1.75.79 1.75 1.764-.783 1.764-1.75 1.764zm13.5 12.268h-3v-5.604c0-3.368-4-3.113-4 0v5.604h-3v-11h3v1.765c1.396-2.586 7-2.777 7 2.476v6.759z"/>
                                </svg>
                            </a>
                        </div>
                    </div>

                    {/* Brands Section - Compact */}
                    <div>
                        <h2 class="footer-title text-white text-base font-semibold mb-2">Brands</h2>
                        <div class="flex flex-col gap-1">
                            <a class="text-blue-50 hover:text-white hover:translate-x-1 transition-all duration-200 text-sm" href="/brand/nike">Nike</a>
                            <a class="text-blue-50 hover:text-white hover:translate-x-1 transition-all duration-200 text-sm" href="/brand/adidas">Adidas</a>
                            <a class="text-blue-50 hover:text-white hover:translate-x-1 transition-all duration-200 text-sm" href="/brand/puma">Puma</a>
                            <a class="text-blue-50 hover:text-white hover:translate-x-1 transition-all duration-200 text-sm" href="/brand/under-armour">Under Armour</a>
                        </div>
                    </div>

                    {/* Navigation Section - Compact */}
                    <div>
                        <h2 class="footer-title text-white text-base font-semibold mb-2">Navigation</h2>
                        <div class="flex flex-col gap-1">
                            <a class="text-blue-50 hover:text-white hover:translate-x-1 transition-all duration-200 text-sm" href="/shop">All Products</a>
                            <a class="text-blue-50 hover:text-white hover:translate-x-1 transition-all duration-200 text-sm" href="/cart">Cart</a>
                            <a class="text-blue-50 hover:text-white hover:translate-x-1 transition-all duration-200 text-sm" href="/about">About</a>
                            <a class="text-blue-50 hover:text-white hover:translate-x-1 transition-all duration-200 text-sm" href="/contact">Contact</a>
                        </div>
                    </div>

                    {/* Contact Section - Compact */}
                    <div>
                        <h2 class="footer-title text-white text-base font-semibold mb-2">Contact</h2>
                        <div class="flex flex-col gap-1">
                            <a class="text-blue-50 hover:text-white hover:translate-x-1 transition-all duration-200 text-sm flex items-center gap-2" href="mailto:matthewtlharvey@gmail.com">
                                <svg aria-hidden="true" xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                                </svg>
                                matthewtlharvey@gmail.com
                            </a>
                            <p class="text-blue-50 text-sm flex items-center gap-2">
                                <svg aria-hidden="true" xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
                                </svg>
                                Leicester, UK
                            </p>
                        </div>
                    </div>
                </div>
            </div>

            {/* Bottom Bar */}
            <div class="border-t border-white/20">
                <div class="max-w-7xl mx-auto px-4 py-6">
                    <div class="flex flex-col md:flex-row justify-between items-center gap-4">
                        <p class="text-blue-50 text-sm">
                            &copy; {new Date().getFullYear()} Spoura. All rights reserved.
                        </p>
                        <div class="flex gap-6">
                            <a class="text-blue-50 hover:text-white text-sm transition-colors" href="/privacy">Privacy Policy</a>
                            <a class="text-blue-50 hover:text-white text-sm transition-colors" href="/terms">Terms of Service</a>
                        </div>
                    </div>
                </div>
            </div>
        </footer>
    )
}
