
<script lang="ts">
	import { TextSelection } from '@tiptap/pm/state';
	import type { Editor } from '@tiptap/core';

	// Type definitions
	interface ToCItem {
		id: string;
		textContent: string;
		level: number;
		isActive: boolean;
		isScrolledOver: boolean;
		itemIndex: number;
		index?: string;
	}

	// Props
	export let items: ToCItem[] = [];
	export let editor: Editor | null = null;

	// Handle item click function
	function onItemClick(e: MouseEvent & { currentTarget: EventTarget & HTMLAnchorElement }, id: string) {
		e.preventDefault();
		console.log('ToC item clicked:', id);

		if (editor) {
			// Find the heading element in the editor
			const headingElement = editor.view.dom.querySelector(`[data-toc-id="${id}"]`) || 
								 editor.view.dom.querySelector(`#${id}`) ||
								 editor.view.dom.querySelector(`h1[id="${id}"], h2[id="${id}"], h3[id="${id}"], h4[id="${id}"], h5[id="${id}"], h6[id="${id}"]`);
			
			console.log('Found heading element:', headingElement);
			
			if (!headingElement) {
				console.warn(`Heading element not found for id: ${id}`);
				return;
			}
			
			// Get the editor position for cursor placement
			const pos = editor.view.posAtDOM(headingElement, 0);

			// Set cursor focus to the heading
			const tr = editor.view.state.tr;
			tr.setSelection(new TextSelection(tr.doc.resolve(pos)));
			editor.view.dispatch(tr);
			editor.view.focus();

			// Update URL hash
			if (history.pushState) {
				history.pushState({}, '', `#${id}`);
			}

			// Find the scrollable container (the main editor area)
			const editorContainer = editor.view.dom.closest('.overflow-auto');
			console.log('Found editor container:', editorContainer);
			
			if (editorContainer) {
				// Get the position of the heading relative to the container
				const containerRect = editorContainer.getBoundingClientRect();
				const headingRect = headingElement.getBoundingClientRect();
				
				// Calculate the scroll position with extra padding for the fixed topbar
				// Adding 80px padding to account for the fixed menubar at the top85
				const scrollTop = editorContainer.scrollTop + (headingRect.top - containerRect.top) - 80;
				
				console.log('Scrolling to position:', scrollTop);
				
				// Smooth scroll to the heading
				editorContainer.scrollTo({
					top: scrollTop,
					behavior: 'smooth'
				});
			} else {
				console.log('Fallback to scrollIntoView');
				// Fallback to element.scrollIntoView if container not found
				// Using 'center' to account for fixed topbar
				headingElement.scrollIntoView({ 
					behavior: 'smooth', 
					block: 'center',
					inline: 'nearest'
				});
			}
		}
	}
</script>

<!-- Main ToC Component -->
{#if items.length === 0}
	<!-- Empty State -->
	<div class="alert alert-info text-sm">
		<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" class="stroke-current shrink-0 w-5 h-5">
			<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path>
		</svg>
		<span>Start editing your document to see the outline.</span>
	</div>
{:else}
	<!-- ToC Items -->
	<ul class="menu menu-sm menu-vertical w-full">
		{#each items as item, i (item.id)}
			<li class="mb-1">
				<a 
					href="#{item.id}" 
					on:click={(e) => onItemClick(e, item.id)} 
					data-item-index={item.itemIndex}
					class="btn btn-ghost btn-sm justify-start text-left no-animation transition-all duration-200 hover:translate-x-1 active:translate-x-0.5"
					class:btn-primary={item.isActive && !item.isScrolledOver}
					class:btn-secondary={item.isScrolledOver}
					style="padding-left: {0.75 + (item.level - 1) * 1}rem; min-height: 2rem; height: auto;"
				>
					<span class="truncate text-xs">{item.textContent}</span>
				</a>
			</li>
		{/each}
	</ul>
{/if}

