<script lang="ts">
	import {
		Heading1,
		Heading2,
		Heading3,
		List,
		ListOrdered,
		CheckSquare,
		Quote,
		Code,
		Minus,
		Image as ImageIcon
	} from 'lucide-svelte';

	let { items = [], command } = $props();

	let selectedIndex = $state(0);
    let itemRefs: HTMLElement[] = $state([]);

	$effect(() => {
		if (items) selectedIndex = 0;
	});

    $effect(() => {
        if (itemRefs[selectedIndex]) {
            itemRefs[selectedIndex].scrollIntoView({
                block: 'nearest',
                inline: 'nearest'
            });
        }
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
			command(item);
		}
	}

	// İkon haritası
	const icons: any = {
		Heading1,
		Heading2,
		Heading3,
		List,
		ListOrdered,
		CheckSquare,
		Quote,
		Code,
		Minus,
		Image: ImageIcon
	};

    export { onKeyDown };
</script>

{#if items.length}
	<div class="card card-compact bg-base-100 shadow-xl border border-base-300 overflow-hidden min-w-[250px] max-w-[300px] z-50">
		<div class="max-h-[300px] overflow-y-auto p-1">
            <span class="text-[10px] uppercase font-bold text-base-content/40 px-2 py-1 block">Basic Blocks</span>
			<ul class="menu menu-sm w-full gap-0.5">
				{#each items as item, index}
					<li>
						<button
                            bind:this={itemRefs[index]}
							class:bg-primary={index === selectedIndex}
							class:text-primary-content={index === selectedIndex}
                            class:hover:bg-base-200={index !== selectedIndex}
							class="flex items-center gap-3 py-2 px-2 w-full text-left rounded-lg transition-colors"
							onclick={() => selectItem(index)}
						>
							{#if icons[item.icon]}
                                <div class="w-8 h-8 rounded border flex items-center justify-center shrink-0 {index === selectedIndex ? 'border-primary-content/20 bg-primary-content/10' : 'border-base-300 bg-base-100'}">
                                    <svelte:component this={icons[item.icon]} size={16} />
                                </div>
							{/if}
							<div class="flex flex-col items-start gap-0 overflow-hidden">
								<span class="font-medium text-sm">{item.title}</span>
								{#if item.description}
									<span class="text-[10px] truncate w-full text-left {index === selectedIndex ? 'opacity-80' : 'opacity-60'}">
										{item.description}
									</span>
								{/if}
							</div>
						</button>
					</li>
				{/each}
			</ul>
		</div>
	</div>
{/if}