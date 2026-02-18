import { mount, unmount } from 'svelte';
import tippy from 'tippy.js';
import MentionList from './MentionList.svelte';

export default {
	items: ({ query, editor }: { query: string; editor: any }) => {
		// Get available notes from editor storage (passed via props)
		const availableNotes = editor.storage.mentionMetadata?.notes || [];
		
		return availableNotes
			.filter((item: any) => 
				item.title.toLowerCase().includes(query.toLowerCase())
			)
			.slice(0, 5);
	},

	render: () => {
		let component: any;
		let popup: any;

		return {
			onStart: (props: any) => {
				// Create a container for the Svelte component
				const container = document.createElement('div');
				
				// Mount the Svelte 5 component
				component = mount(MentionList, {
					target: container,
					props: {
						items: props.items,
						command: (args: any) => {
							props.command(args);
						},
						editor: props.editor
					}
				});

				// Create Tippy popup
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
				// For Svelte 5, we usually recreate or update props. 
				// Since mount() returns the instance exports, not a prop setter directly in the same way,
				// and Svelte 5 components are fine-grained, 
				// the cleanest way with `mount` for dynamic updates in this specific bridging scenario 
				// is often to unmount and remount or use a store if complex.
				// However, `mount` usually handles reactivity if we pass reactive state.
				// But here `props` from Tiptap are plain objects.
				
				// Let's destroy and recreate for simplicity and robustness in this specific bridge case
				// unless we structured MentionList to accept a store.
				
				if (component) {
					unmount(component);
				}
				
				const container = document.createElement('div');
				component = mount(MentionList, {
					target: container,
					props: {
						items: props.items,
						command: (args: any) => {
							props.command(args);
						},
						editor: props.editor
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
				// Call the exported onKeyDown from the component instance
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
	},
};