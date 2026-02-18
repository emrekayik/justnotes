<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { Editor } from '@tiptap/core';
	import StarterKit from '@tiptap/starter-kit';
	import Placeholder from '@tiptap/extension-placeholder';
	import Typography from '@tiptap/extension-typography';
	import Link from '@tiptap/extension-link';
	import TaskList from '@tiptap/extension-task-list';
	import TaskItem from '@tiptap/extension-task-item';
	import Mention from '@tiptap/extension-mention';
    import CodeBlockLowlight from '@tiptap/extension-code-block-lowlight';
    import { all, createLowlight } from 'lowlight';
    import css from 'highlight.js/lib/languages/css';
    import js from 'highlight.js/lib/languages/javascript';
    import ts from 'highlight.js/lib/languages/typescript';
    import html from 'highlight.js/lib/languages/xml';
    import go from 'highlight.js/lib/languages/go';
    import python from 'highlight.js/lib/languages/python';
    import sql from 'highlight.js/lib/languages/sql';
    import json from 'highlight.js/lib/languages/json';
    import bash from 'highlight.js/lib/languages/bash';
    
    // Import the SvelteNodeViewRenderer
    import { SvelteNodeViewRenderer } from 'svelte-tiptap';
    import CodeBlockComponent from './CodeBlockComponent.svelte';

	import suggestion from './suggestion';
    import { Commands, getSuggestionItems, renderSuggestion } from './slash-command';

    // Create lowlight instance with common languages
    const lowlight = createLowlight(all);
    // lowlight.register('html', html);
    // lowlight.register('css', css);
    // lowlight.register('js', js);
    // lowlight.register('ts', ts);
    // lowlight.register('go', go);
    // lowlight.register('python', python);
    // lowlight.register('sql', sql);
    // lowlight.register('json', json);
    // lowlight.register('bash', bash);

	let { 
		content = $bindable(''), 
		isEditable = true,
		notes = [], 
		onNavigate = (id: number) => {}, 
		contentChange = (html: string) => {} 
	} = $props();

	let element: HTMLElement;
	let editor: Editor | null = null;

	onMount(() => {
		editor = new Editor({
			element: element,
			extensions: [
				StarterKit.configure({
                    codeBlock: false, // Disable default code block
                }),
                CodeBlockLowlight.configure({
                    lowlight,
                }).extend({
                    addNodeView() {
                        return SvelteNodeViewRenderer(CodeBlockComponent);
                    },
                }),
				Placeholder.configure({
					placeholder: 'Write something amazing... (Type / for commands, @ for notes)',
				}),
				Typography,
				Link.configure({
					openOnClick: false,
					autolink: true,
				}),
				TaskList,
				TaskItem.configure({
					nested: true,
				}),
				Mention.configure({
					HTMLAttributes: {
						class: 'mention cursor-pointer text-primary font-medium bg-primary/10 px-1 py-0.5 rounded hover:bg-primary/20 transition-colors',
					},
					suggestion,
				}),
                Commands.configure({
                    suggestion: {
                        items: getSuggestionItems,
                        render: renderSuggestion,
                    },
                }),
			],
			content: content,
			editable: isEditable,
			onTransaction: () => {
				editor = editor;
			},
			onUpdate: ({ editor }) => {
				const html = editor.getHTML();
				content = html;
				contentChange(html);
			}
		});

		if (editor) {
			editor.storage.mentionMetadata = { notes };
		}
	});

	$effect(() => {
		if (editor && notes) {
			editor.storage.mentionMetadata = { notes };
		}
	});

	onDestroy(() => {
		if (editor) {
			editor.destroy();
		}
	});

	$effect(() => {
		if (editor && editor.isEditable !== isEditable) {
			editor.setEditable(isEditable);
		}
	});

	function handleClick(event: MouseEvent) {
		const target = event.target as HTMLElement;
		if (target.closest('.mention')) {
			const mention = target.closest('.mention') as HTMLElement;
			const id = mention.getAttribute('data-id');
			if (id) {
				onNavigate(parseInt(id));
			}
		}
	}
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div 
	class="prose max-w-none w-full dark:prose-invert focus:outline-none min-h-[300px]" 
	bind:this={element}
	onclick={handleClick}
></div>

<style>
    /* Styling for Tiptap elements */
    :global(.ProseMirror) {
        min-height: 300px;
        outline: none;
    }
    
    :global(.ProseMirror p.is-editor-empty:first-child::before) {
        color: #adb5bd;
        content: attr(data-placeholder);
        float: left;
        height: 0;
        pointer-events: none;
    }

    /* Task List Styling */
    :global(ul[data-type="taskList"]) {
        list-style: none;
        padding: 0;
    }

    :global(li[data-type="taskItem"]) {
        display: flex;
        gap: 0.5rem;
        align-items: flex-start;
    }

    :global(li[data-type="taskItem"] input[type="checkbox"]) {
        margin-top: 0.3rem;
        cursor: pointer;
    }

    :global(li[data-type="taskItem"][data-checked="true"]) {
        text-decoration: line-through;
        opacity: 0.6;
    }

    /* Code Block Syntax Highlighting (Atom One Dark theme) */
    :global(.hljs-comment),
    :global(.hljs-quote) {
    color: #5c6370;
    font-style: italic;
    }

    :global(.hljs-doctag),
    :global(.hljs-keyword),
    :global(.hljs-formula) {
    color: #c678dd;
    }

    :global(.hljs-section),
    :global(.hljs-name),
    :global(.hljs-selector-tag),
    :global(.hljs-deletion),
    :global(.hljs-subst) {
    color: #e06c75;
    }

    :global(.hljs-literal) {
    color: #56b6c2;
    }

    :global(.hljs-string),
    :global(.hljs-regexp),
    :global(.hljs-addition),
    :global(.hljs-attribute),
    :global(.hljs-meta .hljs-string) {
    color: #98c379;
    }

    :global(.hljs-attr),
    :global(.hljs-variable),
    :global(.hljs-template-variable),
    :global(.hljs-type),
    :global(.hljs-selector-class),
    :global(.hljs-selector-attr),
    :global(.hljs-selector-pseudo),
    :global(.hljs-number) {
    color: #d19a66;
    }

    :global(.hljs-symbol),
    :global(.hljs-bullet),
    :global(.hljs-link),
    :global(.hljs-meta),
    :global(.hljs-selector-id),
    :global(.hljs-title) {
    color: #61aeee;
    }

    :global(.hljs-built_in),
    :global(.hljs-title.class_),
    :global(.hljs-class .hljs-title) {
    color: #e6c07b;
    }

    :global(.hljs-emphasis) {
    font-style: italic;
    }

    :global(.hljs-strong) {
    font-weight: bold;
    }

    :global(.hljs-link) {
    text-decoration: underline;
    }
</style>