<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	// Import type only for type checking, which is removed at runtime
	import type { Chart } from 'chart.js';

	// Using Svelte 5 props
	let { type, data, options } = $props();

	let canvas: HTMLCanvasElement;
	let chartInstance: Chart | null = null;

	onMount(async () => {
		if (canvas) {
			// Dynamically import Chart.js to avoid SSR issues
			const { default: Chart } = await import('chart.js/auto');
			chartInstance = new Chart(canvas, {
				type,
				data,
				options
			});
		}
	});

	onDestroy(() => {
		if (chartInstance) {
			chartInstance.destroy();
		}
	});

	// Reactive update when data changes
	$effect(() => {
		if (chartInstance) {
			chartInstance.data = data;
			chartInstance.update();
		}
	});
</script>

<div class="relative h-full w-full">
	<canvas bind:this={canvas}></canvas>
</div>
