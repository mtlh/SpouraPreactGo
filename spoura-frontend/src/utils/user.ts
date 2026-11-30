import type { Dispatch, StateUpdater } from 'preact/hooks';

/**
 * Small helpers for updating the shared `user` state.
 *
 * These used to live in `pages/Product`, which meant the Header and the Cart imported
 * the entire product page (and its dependencies) into the initial bundle. Keeping them
 * in their own module lets the product route stay a lazy chunk.
 */

export const updateFavourites = (newFavourites: any, setUser: Dispatch<StateUpdater<any>>) => {
	setUser((prevUser: any) => ({
		...prevUser,
		Favourites: newFavourites,
	}));
};

export const updateCart = (
	newCart: any,
	setUser: Dispatch<StateUpdater<any>>,
	setLoading?: (loading: boolean) => void
) => {
	setUser((prevUser: any) => ({
		...prevUser,
		Cart: newCart,
	}));
	setLoading?.(false);
};
