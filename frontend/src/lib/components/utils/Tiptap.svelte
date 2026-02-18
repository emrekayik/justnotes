<script lang="ts">
	import { Editor } from '@tiptap/core';
	import { StarterKit } from '@tiptap/starter-kit';
	import { TableOfContents } from '@tiptap/extension-table-of-contents';
	import { Heading } from '@tiptap/extension-heading';
	import { onMount, onDestroy } from 'svelte';
	import ToC from './ToC.svelte';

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

	interface HierarchicalIndexes {
		[level: number]: number;
	}

	// State variables
	let element: HTMLDivElement;
	let editor: Editor | null = null;
	let items: ToCItem[] = [];

	// Helper function for hierarchical indexes - now works with editor content
	function processItems(items: ToCItem[]): ToCItem[] {
		const indexes: HierarchicalIndexes = {};
		let currentLevel = 1;

		items.forEach((item: ToCItem) => {
			if (item.level < currentLevel) {
				currentLevel = item.level;
			}

			if (!indexes[item.level]) {
				indexes[item.level] = 0;
			}

			indexes[item.level]++;

			// Reset lower level counters
			for (let i = item.level + 1; i <= 6; i++) {
				indexes[i] = 0;
			}

			item.index = Object.keys(indexes)
				.filter((level: string) => indexes[parseInt(level)] > 0)
				.map((level: string) => indexes[parseInt(level)])
				.join('.');
		});

		return items;
	}

	// Update items function
	function setItems(content: ToCItem[]): void {
		console.log('ToC update received:', content);
		items = processItems(content);
		console.log('Processed ToC items:', items);
	}

	// Button click handlers with proper typing
	function toggleHeading(level: 1 | 2 | 3): void {
		if (editor) {
			editor.chain().focus().toggleHeading({ level }).run();
		}
	}

	function setParagraph(): void {
		if (editor) {
			editor.chain().focus().setParagraph().run();
		}
	}

	// Check if heading is active
	function isHeadingActive(level: 1 | 2 | 3): boolean {
		return editor ? editor.isActive('heading', { level }) : false;
	}

	// Check if paragraph is active
	function isParagraphActive(): boolean {
		return editor ? editor.isActive('paragraph') : false;
	}

	onMount((): void => {
		editor = new Editor({
			element: element,
			extensions: [
				StarterKit.configure({
					heading: false, // We'll use our custom heading extension
				}),
				Heading.configure({
					levels: [1, 2, 3, 4, 5, 6],
					HTMLAttributes: {
						class: 'heading',
					},
				}).extend({
					addAttributes() {
						return {
							...this.parent?.(),
							id: {
								default: null,
								rendered: false,
								parseHTML: element => element.getAttribute('id'),
								renderHTML: attributes => {
									if (!attributes.id) {
										return {};
									}
									return { 
										id: attributes.id,
										'data-toc-id': attributes.id 
									};
								},
							},
						};
					},
					renderHTML({ node, HTMLAttributes }) {
						const hasId = HTMLAttributes.id;
						if (!hasId) {
							// Generate ID from text content
							const textContent = node.textContent || '';
							const id = textContent.toLowerCase()
								.replace(/[^a-z0-9]+/g, '-')
								.replace(/-+/g, '-')
								.replace(/^-|-$/g, '');
							HTMLAttributes.id = id;
							HTMLAttributes['data-toc-id'] = id;
						}
						
						const level = node.attrs.level;
						return [`h${level}`, HTMLAttributes, 0];
					},
				}),
				TableOfContents.configure({
					onUpdate(content: ToCItem[]): void {
						setItems(content);
					}
				})
			],
			editorProps: {
				attributes: {
					class: 'prose prose-lg max-w-none prose-base-content focus:outline-none p-6'
				}
			},
			content: `
        <h1 id="introduction">Introduction</h1>
        <p>
          This is a basic <em>basic</em> example of <strong>Tiptap</strong>. Sure, there are all kind of basic text styles you'd probably expect from a text editor. But wait until you see the lists:
        </p>
        <ul>
          <li>
            That's a bullet list with one …
          </li>
          <li>
            … or two list items.
          </li>
        </ul>
        <h2 id="features">Features</h2>
        <p>
          Isn't that great? And all of that is editable. But wait, there's more. Let's try a code block:
        </p>
<pre><code class="language-css">body {
  display: none;
}</code></pre>
        <h3 id="code-examples">Code Examples</h3>
        <p>
          I know, I know, this is impressive. It's only the tip of the iceberg though. Give it a try and click a little bit around. Don't forget to check the other examples too.
        </p>
        <h2 id="conclusion">Conclusion</h2>
        <blockquote>
          Wow, that's amazing. Good work, boy! 👏
          <br />
          — Mom
        </blockquote>
      `,
			onTransaction: (): void => {
				// Force reactivity update
				editor = editor;
			},
			onCreate: ({ editor }): void => {
				console.log('Editor created with content:', editor.getHTML());
			},
		});
	});
	
	onDestroy((): void => {
		if (editor) {
			editor.destroy();
		}
	});
</script>

<div class="flex h-screen bg-base-100">
	{#if editor}
		<!-- Floating Toolbar with DaisyUI -->
		<div class="fixed top-16 left-4 z-10 flex flex-col gap-2">
			<div class="btn-group btn-group-vertical bg-base-100 shadow-lg rounded-lg">
				<button
					class="btn btn-sm"
					class:btn-primary={isHeadingActive(1)}
					class:btn-ghost={!isHeadingActive(1)}
					on:click={() => toggleHeading(1)}
					type="button"
					aria-label="Toggle Heading 1"
				>
					H1
				</button>
				<button
					class="btn btn-sm"
					class:btn-primary={isHeadingActive(2)}
					class:btn-ghost={!isHeadingActive(2)}
					on:click={() => toggleHeading(2)}
					type="button"
					aria-label="Toggle Heading 2"
				>
					H2
				</button>
				<button
					class="btn btn-sm"
					class:btn-primary={isHeadingActive(3)}
					class:btn-ghost={!isHeadingActive(3)}
					on:click={() => toggleHeading(3)}
					type="button"
					aria-label="Toggle Heading 3"
				>
					H3
				</button>
				<button
					class="btn btn-sm"
					class:btn-primary={isParagraphActive()}
					class:btn-ghost={!isParagraphActive()}
					on:click={setParagraph}
					type="button"
					aria-label="Set Paragraph"
				>
					P
				</button>
			</div>
		</div>
	{/if}

	<!-- Main Editor Area -->
	<div class="flex-1 overflow-auto bg-base-100">
		<div bind:this={element} class="min-h-full"></div>
	</div>

	<!-- Sidebar with DaisyUI -->
	<div class="w-80 bg-base-200 border-l border-base-300 flex flex-col">
		<div class="p-4 border-b border-base-300">
			<h3 class="text-lg font-semibold text-base-content">Table of Contents</h3>
		</div>
		<div class="flex-1 overflow-auto p-4">
			<div class="space-y-2">
				<ToC {editor} {items} />
			</div>
		</div>
	</div>
</div>

<style>
	/* Custom prose styling to work with DaisyUI themes */
	:global(.prose) {
		color: oklch(var(--bc));
		max-width: none;
	}

	:global(.prose h1) {
		color: oklch(var(--bc));
		font-size: 2.25rem;
		line-height: 2.5rem;
		font-weight: 800;
		margin-top: 2rem;
		margin-bottom: 1rem;
	}

	:global(.prose h2) {
		color: oklch(var(--bc));
		font-size: 1.875rem;
		line-height: 2.25rem;
		font-weight: 700;
		margin-top: 1.75rem;
		margin-bottom: 0.875rem;
	}

	:global(.prose h3) {
		color: oklch(var(--bc));
		font-size: 1.5rem;
		line-height: 2rem;
		font-weight: 600;
		margin-top: 1.5rem;
		margin-bottom: 0.75rem;
	}

	:global(.prose p) {
		color: oklch(var(--bc));
		margin-bottom: 1.25rem;
		line-height: 1.75;
	}

	:global(.prose strong) {
		color: oklch(var(--bc));
		font-weight: 600;
	}

	:global(.prose em) {
		color: oklch(var(--bc));
		font-style: italic;
	}

	:global(.prose ul, .prose ol) {
		color: oklch(var(--bc));
		margin-bottom: 1.25rem;
		padding-left: 1.625rem;
	}

	:global(.prose li) {
		margin-bottom: 0.5rem;
	}

	:global(.prose blockquote) {
		border-left: 4px solid oklch(var(--p));
		padding-left: 1rem;
		margin: 1.5rem 0;
		font-style: italic;
		color: oklch(var(--bc) / 0.7);
		background: oklch(var(--b2));
		border-radius: 0.5rem;
		padding: 1rem;
	}

	:global(.prose pre) {
		background: oklch(var(--b2));
		border: 1px solid oklch(var(--b3));
		border-radius: 0.75rem;
		padding: 1.5rem;
		margin: 1.5rem 0;
		overflow-x: auto;
		font-family: 'JetBrains Mono', 'Fira Code', 'Cascadia Code', Consolas, 'Courier New', monospace;
	}

	:global(.prose code) {
		background: oklch(var(--b2));
		color: oklch(var(--ac));
		padding: 0.25rem 0.375rem;
		border-radius: 0.375rem;
		font-family: 'JetBrains Mono', 'Fira Code', 'Cascadia Code', Consolas, 'Courier New', monospace;
		font-size: 0.875em;
		font-weight: 500;
	}

	:global(.prose pre code) {
		background: transparent;
		padding: 0;
		border-radius: 0;
		color: oklch(var(--bc));
	}

	:global(.prose a) {
		color: oklch(var(--p));
		text-decoration: underline;
		font-weight: 500;
	}

	:global(.prose a:hover) {
		color: oklch(var(--pf));
	}

	/* Focus styles for editor */
	:global(.ProseMirror:focus) {
		outline: 2px solid oklch(var(--p));
		outline-offset: 2px;
		border-radius: 0.5rem;
	}

	/* Selection styles */
	:global(.ProseMirror ::selection) {
		background: oklch(var(--p) / 0.3);
		color: oklch(var(--pc));
	}

	/* Additional selection styles for better visibility */
	:global(.ProseMirror *::selection) {
		background: oklch(var(--p) / 0.3);
		color: oklch(var(--pc));
	}

	/* Text selection in headings */
	:global(.prose h1::selection, .prose h2::selection, .prose h3::selection) {
		background: oklch(var(--p) / 0.4);
		color: oklch(var(--pc));
	}

	/* Text selection in code blocks */
	:global(.prose pre::selection, .prose code::selection) {
		background: oklch(var(--a) / 0.3);
		color: oklch(var(--ac));
	}

	/* Text selection in blockquotes */
	:global(.prose blockquote::selection) {
		background: oklch(var(--s) / 0.3);
		color: oklch(var(--sc));
	}

	/* Placeholder styling */
	:global(.ProseMirror p.is-editor-empty:first-child::before) {
		color: oklch(var(--bc) / 0.4);
		content: attr(data-placeholder);
		float: left;
		height: 0;
		pointer-events: none;
	}

	/* Responsive adjustments */
	@media (max-width: 768px) {
		:global(.prose h1) {
			font-size: 1.875rem;
			line-height: 2.25rem;
		}

		:global(.prose h2) {
			font-size: 1.5rem;
			line-height: 2rem;
		}

		:global(.prose h3) {
			font-size: 1.25rem;
			line-height: 1.75rem;
		}
	}
</style>