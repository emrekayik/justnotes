<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import Menubar from '$lib/components/global/Menubar.svelte';
	import { theme } from '$lib/stores/theme';
	import { onMount } from 'svelte';
	import { isLoading } from 'svelte-i18n';
	import '../app.css';

	let { children } = $props();

	// Initialize theme from Wails backend on app startup
	onMount(async () => {
		await theme.init();
	});
	afterNavigate(() => {
		window.HSStaticMethods.autoInit();
	});
</script>

<svelte:head>
	<meta name="color-scheme" content={$theme == 'system' ? 'light dark' : $theme} />
</svelte:head>

{#if $isLoading}
	<div class="flex h-screen w-full items-center justify-center bg-base-100">
		<span class="loading loading-spinner loading-lg text-primary"></span>
	</div>
{:else}
	<Menubar />
	<main class="h-screen max-w-full overflow-auto overflow-x-hidden pt-12">
		<div class="">
			{@render children?.()}
		</div>
	</main>
{/if}
