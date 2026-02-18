<script lang="ts">
	import { Color } from '@tiptap/extension-text-style';
	import { ListItem } from '@tiptap/extension-list';
	import { TextStyle } from '@tiptap/extension-text-style';
	import StarterKit from '@tiptap/starter-kit';
	import { Editor } from '@tiptap/core';
	import { onMount } from 'svelte';

	let element: HTMLDivElement;
	let editor: Editor | null = null;

	onMount(() => {
		editor = new Editor({
			element: element,
			extensions: [
				Color.configure({ types: [TextStyle.name, ListItem.name] }),
				TextStyle,
				StarterKit
			],
			editorProps: {
				attributes: {
					class: 'prose prose-lg max-w-none prose-base-content focus:outline-none p-6'
				}
			},
			content: `
            <h2>
              Hi there,
            </h2>
            <p>
              this is a <em>basic</em> example of <strong>Tiptap</strong>. Sure, there are all kind of basic text styles you’d probably expect from a text editor. But wait until you see the lists:
            </p>
            <ul>
              <li>
                That’s a bullet list with one …
              </li>
              <li>
                … or two list items.
              </li>
            </ul>
            <p>
              Isn’t that great? And all of that is editable. But wait, there’s more. Let’s try a code block:
            </p>
            <pre><code class="language-css">body {
  display: none;
}</code></pre>
            <p>
              I know, I know, this is impressive. It’s only the tip of the iceberg though. Give it a try and click a little bit around. Don’t forget to check the other examples too.
            </p>
            <blockquote>
              Wow, that’s amazing. Good work, boy! 👏
              <br />
              — Mom
            </blockquote>
          `,
			onTransaction: () => {
				// force re-render so `editor.isActive` works as expected
				editor = editor;
			}
		});
	});
</script>

{#if editor}
	<div class="bg-base-100 p-4 border-b border-base-300 hidden">
		<div class="flex flex-wrap gap-2">
			<!-- Text Formatting -->
			<div class="btn-group">
				<button
					on:click={() => editor && editor.chain().focus().toggleBold().run()}
					disabled={!editor || !editor.can().chain().focus().toggleBold().run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('bold')}
					class:btn-ghost={!editor || !editor.isActive('bold')}
				>
					<strong>B</strong>
				</button>
				<button
					on:click={() => editor && editor.chain().focus().toggleItalic().run()}
					disabled={!editor || !editor.can().chain().focus().toggleItalic().run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('italic')}
					class:btn-ghost={!editor || !editor.isActive('italic')}
				>
					<em>I</em>
				</button>
				<button
					on:click={() => editor && editor.chain().focus().toggleStrike().run()}
					disabled={!editor || !editor.can().chain().focus().toggleStrike().run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('strike')}
					class:btn-ghost={!editor || !editor.isActive('strike')}
				>
					<s>S</s>
				</button>
				<button
					on:click={() => editor && editor.chain().focus().toggleCode().run()}
					disabled={!editor || !editor.can().chain().focus().toggleCode().run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('code')}
					class:btn-ghost={!editor || !editor.isActive('code')}
				>
					&lt;/&gt;
				</button>
			</div>

			<div class="divider divider-horizontal"></div>

			<!-- Headings -->
			<div class="btn-group">
				<button
					on:click={() => editor && editor.chain().focus().setParagraph().run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('paragraph')}
					class:btn-ghost={!editor || !editor.isActive('paragraph')}
				>
					P
				</button>
				<button
					on:click={() => editor && editor.chain().focus().toggleHeading({ level: 1 }).run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('heading', { level: 1 })}
					class:btn-ghost={!editor || !editor.isActive('heading', { level: 1 })}
				>
					H1
				</button>
				<button
					on:click={() => editor && editor.chain().focus().toggleHeading({ level: 2 }).run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('heading', { level: 2 })}
					class:btn-ghost={!editor || !editor.isActive('heading', { level: 2 })}
				>
					H2
				</button>
				<button
					on:click={() => editor && editor.chain().focus().toggleHeading({ level: 3 }).run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('heading', { level: 3 })}
					class:btn-ghost={!editor || !editor.isActive('heading', { level: 3 })}
				>
					H3
				</button>
			</div>

			<div class="divider divider-horizontal"></div>

			<!-- Lists -->
			<div class="btn-group">
				<button
					on:click={() => editor && editor.chain().focus().toggleBulletList().run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('bulletList')}
					class:btn-ghost={!editor || !editor.isActive('bulletList')}
				>
					• List
				</button>
				<button
					on:click={() => editor && editor.chain().focus().toggleOrderedList().run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('orderedList')}
					class:btn-ghost={!editor || !editor.isActive('orderedList')}
				>
					1. List
				</button>
			</div>

			<div class="divider divider-horizontal"></div>

			<!-- Blocks -->
			<div class="btn-group">
				<button
					on:click={() => editor && editor.chain().focus().toggleCodeBlock().run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('codeBlock')}
					class:btn-ghost={!editor || !editor.isActive('codeBlock')}
				>
					Code
				</button>
				<button
					on:click={() => editor && editor.chain().focus().toggleBlockquote().run()}
					class="btn btn-sm"
					class:btn-primary={editor && editor.isActive('blockquote')}
					class:btn-ghost={!editor || !editor.isActive('blockquote')}
				>
					Quote
				</button>
			</div>

			<div class="divider divider-horizontal"></div>

			<!-- Actions -->
			<div class="btn-group">
				<button
					on:click={() => editor && editor.chain().focus().undo().run()}
					disabled={!editor || !editor.can().chain().focus().undo().run()}
					class="btn btn-sm btn-ghost"
				>
					↶ Undo
				</button>
				<button
					on:click={() => editor && editor.chain().focus().redo().run()}
					disabled={!editor || !editor.can().chain().focus().redo().run()}
					class="btn btn-sm btn-ghost"
				>
					↷ Redo
				</button>
			</div>

			<div class="divider divider-horizontal"></div>

			<!-- Clear Actions -->
			<div class="btn-group">
				<button 
					on:click={() => editor && editor.chain().focus().unsetAllMarks().run()}
					class="btn btn-sm btn-outline btn-warning"
				>
					Clear Marks
				</button>
				<button
					on:click={() => editor && editor.chain().focus().clearNodes().run()}
					disabled={!editor || !editor.can().chain().focus().clearNodes().run()}
					class="btn btn-sm btn-outline btn-error"
				>
					Clear Nodes
				</button>
			</div>
		</div>
	</div>
{/if}
<div bind:this={element} class="prose prose-lg max-w-none prose-base-content p-6 bg-base-100 min-h-96"></div>

