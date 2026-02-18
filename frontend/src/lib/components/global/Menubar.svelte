<script lang="ts">
	import {
		WindowClose,
		IsMaximized,
		WindowMinimise,
		WindowMaximise,
		WindowUnmaximise
	} from '$lib/wailsjs/go/main/App';
	import { theme } from '$lib/stores/theme';
	import { t, locale, getLocaleFromPathname } from 'svelte-i18n';
	import { Settings, Globe } from 'lucide-svelte';

	// Theme toggle function
	async function toggleTheme(event: MouseEvent) {
		await theme.toggle(event);
	}

	// Function to set the locale
	function setLocale(newLocale: string) {
		locale.set(newLocale);
		// Optionally, persist the preference (e.g., in localStorage or Wails runtime)
	}

	// items for menu
	$: menuItems = [
		{ name: $t('navigation.home'), href: '/' },
		{ name: $t('navigation.statistics'), href: '/statistics' }
	];
</script>

<div
	class="draggable fixed top-0 right-0 left-0 z-50 flex h-12 w-full items-center justify-between border-b border-base-300 bg-clip-padding px-4 shadow-xs backdrop-blur-sm backdrop-filter select-none"
>
	<div class="flex items-center space-x-2" style="--wails-draggable:drag">
		<div>
			<button
				class="btn text-sm font-bold btn-ghost btn-sm"
				popovertarget="popover-1"
				style="anchor-name:--anchor-1"
			>
				{$t('app.name')}
			</button>
			<ul
				class="menu dropdown w-52 rounded-box bg-base-100 px-0 pt-0 pb-2 shadow-sm"
				popover
				id="popover-1"
				style="position-anchor:--anchor-1"
			>
				<li>
					<a href="/about" class="rounded-xl font-medium">{$t('settings.about')}</a>
				</li>
				<li>
					<a href="/settings" class="rounded-xl font-medium">
						{$t('settings.title')}
					</a>
				</li>
			</ul>
		</div>
		<!-- ... existing menuItems loop for larger screens ... -->
		<div class="hidden sm:block">
			<ul class="menu menu-horizontal">
				{#each menuItems as item (item.href)}
					<li>
						<a class="btn text-sm font-bold btn-ghost btn-sm" href={item.href}>{item.name}</a>
					</li>
				{/each}
			</ul>
		</div>
		<!-- ... existing mobile menu ... -->
		<div class="dropdown block sm:hidden">
			<div tabindex="0" role="button" class="btn btn-circle btn-ghost">
				<svg
					xmlns="http://www.w3.org/2000/svg"
					fill="none"
					viewBox="0 0 24 24"
					class="inline-block h-5 w-5 stroke-current"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M5 12h.01M12 12h.01M19 12h.01M6 12a1 1 0 11-2 0 1 1 0 012 0zm7 0a1 1 0 11-2 0 1 1 0 012 0zm7 0a1 1 0 11-2 0 1 1 0 012 0z"
					></path>
				</svg>
			</div>
			<ul class="dropdown-content menu z-1 mt-3 w-32 menu-sm rounded-box bg-base-100 p-2 shadow">
				{#each menuItems as item (item.href)}
					<li>
						<a class="btn text-sm font-bold btn-ghost btn-sm" href={item.href}>{item.name}</a>
					</li>
				{/each}
			</ul>
		</div>
		<!-- Theme Toggle Button -->
		<button
			type="button"
			class="btn btn-circle btn-ghost btn-sm"
			on:click={toggleTheme}
			title="Toggle theme"
		>
			{#if $theme === 'dark'}
				<!-- Sun icon for dark mode -->
				<svg class="h-4 w-4" fill="currentColor" viewBox="0 0 20 20">
					<path
						fill-rule="evenodd"
						d="M10 2a1 1 0 011 1v1a1 1 0 11-2 0V3a1 1 0 011-1zm4 8a4 4 0 11-8 0 4 4 0 018 0zm-.464 4.95l.707.707a1 1 0 001.414-1.414l-.707-.707a1 1 0 00-1.414 1.414zm2.12-10.607a1 1 0 010 1.414l-.706.707a1 1 0 11-1.414-1.414l.707-.707a1 1 0 011.414 0zM17 11a1 1 0 100-2h-1a1 1 0 100 2h1zm-7 4a1 1 0 011 1v1a1 1 0 11-2 0v-1a1 1 0 011-1zM5.05 6.464A1 1 0 106.465 5.05l-.708-.707a1 1 0 00-1.414 1.414l.707.707zm1.414 8.486l-.707.707a1 1 0 01-1.414-1.414l.707-.707a1 1 0 011.414 1.414zM4 11a1 1 0 100-2H3a1 1 0 000 2h1z"
						clip-rule="evenodd"
					></path>
				</svg>
			{:else}
				<!-- Moon icon for light mode -->
				<svg class="h-4 w-4" fill="currentColor" viewBox="0 0 20 20">
					<path d="M17.293 13.293A8 8 0 016.707 2.707a8.001 8.001 0 1010.586 10.586z"></path>
				</svg>
			{/if}
		</button>
	</div>
	<div class="window-controls flex gap-2">
		<button
			type="button"
			class="btn btn-circle h-4 w-4 bg-green-500 transition-all duration-300 btn-xs hover:bg-green-600 hover:shadow-[0_0_30px_rgba(99,102,241,0.6)]"
			aria-label="Close window"
			on:click={WindowMinimise}
		>
		</button>
		<button
			type="button"
			class="btn btn-circle h-4 w-4 bg-yellow-500 transition-all duration-300 btn-xs hover:bg-yellow-600 hover:shadow-[0_0_30px_rgba(99,102,241,0.6)]"
			aria-label="Close window"
			on:click={() => {
				IsMaximized().then((isMax) => {
					if (isMax) {
						WindowUnmaximise();
					} else {
						WindowMaximise();
					}
				});
			}}
		>
		</button>
		<button
			type="button"
			class="btn btn-circle h-4 w-4 bg-red-500 transition-all duration-300 btn-xs hover:bg-red-600 hover:shadow-[0_0_30px_rgba(99,102,241,0.6)]"
			aria-label="Close window"
			on:click={WindowClose}
		>
		</button>
	</div>
</div>
