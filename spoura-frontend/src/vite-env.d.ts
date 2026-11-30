/// <reference types="vite/client" />

interface ImportMetaEnv {
	/** Overrides the API origin, e.g. a same-origin proxy like `/api`. */
	readonly VITE_API_BASE_URL?: string;
}

interface ImportMeta {
	readonly env: ImportMetaEnv;
}
