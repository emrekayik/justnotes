import { Extension } from '@tiptap/core';
import Suggestion from '@tiptap/suggestion';
import { mount, unmount } from 'svelte';
import tippy from 'tippy.js';
import CommandList from './CommandList.svelte';

const Commands = Extension.create({
	name: 'slash-commands',

	addOptions() {
		return {
			suggestion: {
				char: '/',
				command: ({ editor, range, props }: any) => {
					props.command({ editor, range });
				},
			},
		};
	},

	addProseMirrorPlugins() {
		return [
			Suggestion({
				editor: this.editor,
				...this.options.suggestion,
			}),
		];
	},
});

const getSuggestionItems = ({ query }: { query: string }) => {
	return [
		{
			title: 'Heading 1',
			description: 'Big section heading.',
			icon: 'Heading1',
			command: ({ editor, range }: any) => {
				editor.chain().focus().deleteRange(range).setNode('heading', { level: 1 }).run();
			},
		},
		{
			title: 'Heading 2',
			description: 'Medium section heading.',
			icon: 'Heading2',
			command: ({ editor, range }: any) => {
				editor.chain().focus().deleteRange(range).setNode('heading', { level: 2 }).run();
			},
		},
		{
			title: 'Heading 3',
			description: 'Small section heading.',
			icon: 'Heading3',
			command: ({ editor, range }: any) => {
				editor.chain().focus().deleteRange(range).setNode('heading', { level: 3 }).run();
			},
		},
		{
			title: 'Bullet List',
			description: 'Create a simple bullet list.',
			icon: 'List',
			command: ({ editor, range }: any) => {
				editor.chain().focus().deleteRange(range).toggleBulletList().run();
			},
		},
		{
			title: 'Numbered List',
			description: 'Create a list with numbering.',
			icon: 'ListOrdered',
			command: ({ editor, range }: any) => {
				editor.chain().focus().deleteRange(range).toggleOrderedList().run();
			},
		},
        {
			title: 'Task List',
			description: 'Track tasks with a todo list.',
			icon: 'CheckSquare',
			command: ({ editor, range }: any) => {
				editor.chain().focus().deleteRange(range).toggleTaskList().run();
			},
		},
		{
			title: 'Quote',
			description: 'Capture a quote.',
			icon: 'Quote',
			command: ({ editor, range }: any) => {
				editor.chain().focus().deleteRange(range).toggleBlockquote().run();
			},
		},
        {
			title: 'Code Block',
			description: 'Capture a code snippet.',
			icon: 'Code',
			command: ({ editor, range }: any) => {
				editor.chain().focus().deleteRange(range).toggleCodeBlock().run();
			},
		},
        {
			title: 'Divider',
			description: 'Visually divide blocks.',
			icon: 'Minus',
			command: ({ editor, range }: any) => {
				editor.chain().focus().deleteRange(range).setHorizontalRule().run();
			},
		},
	].filter((item) => item.title.toLowerCase().includes(query.toLowerCase()));
};

const renderSuggestion = () => {
	let component: any;
	let popup: any;

	return {
		onStart: (props: any) => {
			const container = document.createElement('div');
			component = mount(CommandList, {
				target: container,
				props: {
					items: props.items,
					command: (item: any) => {
						item.command(props);
					},
				}
			});

			if (!props.clientRect) {
				return;
			}

			popup = tippy('body', {
				getReferenceClientRect: props.clientRect,
				appendTo: () => document.body,
				content: container,
				showOnCreate: true,
				interactive: true,
				trigger: 'manual',
				placement: 'bottom-start',
			});
		},

		onUpdate(props: any) {
			if (component) {
				unmount(component);
			}
            
            const container = document.createElement('div');
			component = mount(CommandList, {
				target: container,
				props: {
					items: props.items,
					command: (item: any) => {
						item.command(props);
					},
				}
			});

			if (!props.clientRect) {
				return;
			}

			popup[0].setProps({
				getReferenceClientRect: props.clientRect,
				content: container,
			});
		},

		onKeyDown(props: any) {
			if (props.event.key === 'Escape') {
				popup[0].hide();
				return true;
			}
			return component?.onKeyDown?.(props);
		},

		onExit() {
			if (popup) {
				popup[0].destroy();
			}
			if (component) {
				unmount(component);
			}
		},
	};
};

export { Commands, getSuggestionItems, renderSuggestion };