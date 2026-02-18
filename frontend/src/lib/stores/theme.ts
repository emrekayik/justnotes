import { writable } from 'svelte/store';

export type Theme = 'light' | 'dark' | 'system';

// Dynamic imports to handle potential timing issues
async function getWailsThemeMethods() {
	try {
		const { GetTheme, SetTheme, ToggleTheme } = await import('$lib/wailsjs/go/main/App');
		return { GetTheme, SetTheme, ToggleTheme };
	} catch (error) {
		console.error('Failed to import Wails theme methods:', error);
		return null;
	}
}

// Create the theme store
function createThemeStore() {
	const { subscribe, set } = writable<Theme>('light');

	return {
		subscribe,

		// Initialize theme from Wails backend
		async init() {
			const methods = await getWailsThemeMethods();
			if (!methods) {
				console.warn('Wails theme methods not available, using default theme');
				set('light');
				this.applyTheme('light');
				return;
			}

			try {
				const savedTheme = await methods.GetTheme();
				set(savedTheme as Theme);
				this.applyTheme(savedTheme as Theme);
			} catch (error) {
				console.error('Failed to load theme from backend:', error);
				set('light');
				this.applyTheme('light');
			}
		},

		// Set theme and save to backend
		async setTheme(newTheme: Theme) {
			const methods = await getWailsThemeMethods();
			if (!methods) {
				console.warn('Wails theme methods not available');
				set(newTheme);
				this.applyTheme(newTheme);
				return;
			}

			try {
				await methods.SetTheme(newTheme);
				set(newTheme);
				this.applyTheme(newTheme);
			} catch (error) {
				console.error('Failed to save theme to backend:', error);
			}
		},

		// Toggle between light and dark themes
		async toggle(event?: MouseEvent) {
			const methods = await getWailsThemeMethods();

			const performToggle = async () => {
				if (!methods) {
					console.warn('Wails theme methods not available');
					// Fallback to local toggle
					const currentTheme = await new Promise<Theme>((resolve) => {
						const unsubscribe = subscribe((value) => {
							unsubscribe();
							resolve(value);
						});
					});
					const newTheme = currentTheme === 'light' ? 'dark' : 'light';
					set(newTheme);
					this.applyTheme(newTheme);
					return newTheme;
				}

				try {
					const newTheme = await methods.ToggleTheme();
					set(newTheme as Theme);
					this.applyTheme(newTheme as Theme);
					return newTheme;
				} catch (error) {
					console.error('Failed to toggle theme:', error);
					return 'light';
				}
			};

			// Check for View Transition support
			// @ts-ignore - Types might not be up to date for startViewTransition
			if (!document.startViewTransition) {
				return performToggle();
			}

			const x = event?.clientX ?? window.innerWidth / 2;
			const y = event?.clientY ?? window.innerHeight / 2;
			const endRadius = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));

			// @ts-ignore
			const transition = document.startViewTransition(async () => {
				await performToggle();
			});

			// @ts-ignore
			transition.ready.then(() => {
				const clipPath = [
					`circle(0px at ${x}px ${y}px)`,
					`circle(${endRadius}px at ${x}px ${y}px)`
				];
				document.documentElement.animate(
					{
						clipPath: clipPath
					},
					{
						duration: 500,
						easing: 'ease-in',
						pseudoElement: '::view-transition-new(root)'
					}
				);
			});
		},

		// Apply theme to document
		applyTheme(theme: Theme) {
			if (typeof document !== 'undefined') {
				const html = document.documentElement;

				if (theme === 'system') {
					// Remove data-theme and let CSS handle system preference
					html.removeAttribute('data-theme');
					html.classList.remove('light', 'dark');
				} else {
					html.setAttribute('data-theme', theme);
					html.classList.remove('light', 'dark');
					html.classList.add(theme);
				}
			}
		}
	};
}

export const theme = createThemeStore();
