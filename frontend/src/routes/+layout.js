import '$lib/i18n/index';

export const prerender = true;
export const ssr = false;
export const csr = true;

export async function load() {
	// CSR only, no need to wait for i18n explicitly here
}
