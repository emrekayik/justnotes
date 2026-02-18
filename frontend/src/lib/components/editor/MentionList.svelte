<script lang="ts">
	import { onMount } from 'svelte';

	let { items = [], command, editor } = $props();

	let selectedIndex = $state(0);

	// Watch for changes in items to reset selection
	$effect(() => {
		if (items) selectedIndex = 0;
	});

	function onKeyDown({ event }: { event: KeyboardEvent }) {
		if (event.key === 'ArrowUp') {
			upHandler();
			return true;
		}

		if (event.key === 'ArrowDown') {
			downHandler();
			return true;
		}

		if (event.key === 'Enter') {
			enterHandler();
			return true;
		}

		return false;
	}

	function upHandler() {
		selectedIndex = (selectedIndex + items.length - 1) % items.length;
	}

	function downHandler() {
		selectedIndex = (selectedIndex + 1) % items.length;
	}

	function enterHandler() {
		selectItem(selectedIndex);
	}

	function selectItem(index: number) {
		const item = items[index];
		if (item) {
			command({ id: item.id, label: item.title });
		}
	}

	// Expose onKeyDown to be called from Tiptap suggestion
	export { onKeyDown };
</script>

{#if items.length}
	<div class="card card-compact bg-base-100 shadow-xl border border-base-300 overflow-hidden min-w-[200px] max-w-[300px]">
		<ul class="menu menu-sm bg-base-100 w-full p-1 gap-1">
			{#each items as item, index}
				<li>
					<button
						class:active={index === selectedIndex}
						class="flex flex-col items-start gap-0 py-2"
						onclick={() => selectItem(index)}
					>
						<span class="font-medium truncate w-full text-left">{item.title || 'Untitled'}</span>
						{#if item.updatedAt}
							<span class="text-[10px] opacity-50">
								{new Date(item.updatedAt).toLocaleDateString()}
							</span>
						{/if}
					</button>
				</li>
			{/each}
		</ul>
	</div>
{:else}
    <div class="card card-compact bg-base-100 shadow-xl border border-base-300 p-2">
        <span class="text-xs opacity-50 px-2">No notes found</span>
    </div>
{/if}