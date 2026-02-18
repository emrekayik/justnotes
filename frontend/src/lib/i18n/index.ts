import {
	init,
	register,
	dictionary,
	locale
} from 'svelte-i18n';

import en from './en.json';
import tr from './tr.json';

// Statik yükleme (daha güvenilir)
dictionary.set({
	en: en,
	tr: tr
});

/*
register('en', () => import('./en.json'));
register('tr', () => import('./tr.json'));
*/

// Tarayıcı diline bakabilir veya varsayılanı 'en' olarak belirleyebiliriz.
// Şimdilik varsayılanı 'en' olarak ayarlıyorum.
init({
	fallbackLocale: 'en',
	initialLocale: 'en'
});