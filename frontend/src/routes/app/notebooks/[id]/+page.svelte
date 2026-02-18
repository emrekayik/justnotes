<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import { GetNotebook, GetNotesForNotebook, CreateNote, UpdateNote, DeleteNote } from '$lib/wailsjs/go/main/App';
	import type { main } from '$lib/wailsjs/go/models';
	import { Plus, Trash2, Edit, GripVertical } from 'lucide-svelte';

	let notebook = $state<main.Notebook | null>(null);
	let notes = $state<main.Note[]>([]);
	const notebookId = parseInt($page.params.id);

	let categories = $derived([...new Set(notes.map(n => n.category || 'Uncategorized'))]);

	onMount(async () => {
		notebook = await GetNotebook(notebookId);
		notes = await GetNotesForNotebook(notebookId);
	});

	async function createNote() {
		const title = prompt('Enter note title:');
		if (title) {
			const newNote = await CreateNote(notebookId, title, '', 'Uncategorized');
			notes = [newNote, ...notes];
		}
	}

	async function deleteNote(id: number) {
		if (confirm('Are you sure you want to delete this note?')) {
			await DeleteNote(id);
			notes = notes.filter(n => n.id !== id);
		}
	}
	
	async function updateNote(note: main.Note) {
		const newContent = prompt('Update note content:', note.content);
		if (newContent !== null) {
			const updatedNote = await UpdateNote(note.id, note.title, newContent, note.category);
			notes = notes.map(n => n.id === note.id ? updatedNote : n);
		}
	}

	function getNotesByCategory(category: string) {
		return notes.filter(n => (n.category || 'Uncategorized') === category);
	}

</script>

<div class="p-6 h-full flex flex-col">
	{#if notebook}
		<div class="flex items-center justify-between mb-6">
			<h1 class="text-3xl font-bold">{notebook.title}</h1>
			<button class="btn btn-primary btn-sm gap-2" onclick={createNote}>
				<Plus size={18}/>
				New Note
			</button>
		</div>

		<div class="flex-1 overflow-y-auto">
			{#each categories as category (category)}
				<div class="mb-8">
					<h2 class="text-xl font-semibold mb-3 capitalize flex items-center gap-2">
						<GripVertical size={20} class="text-base-content/40" />
						{category}
					</h2>
					<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
						{#each getNotesByCategory(category) as note (note.id)}
							<div class="card bg-base-100 shadow-md border border-base-200 group">
								<div class="card-body p-4">
									<h3 class="card-title text-base">{note.title}</h3>
									<p class="text-sm text-base-content/70 flex-1">{note.content || 'No content'}</p>
									<div class="card-actions justify-end mt-2">
										<button class="btn btn-xs btn-ghost" onclick={() => updateNote(note)}><Edit size={14}/></button>
										<button class="btn btn-xs btn-ghost text-error" onclick={() => deleteNote(note.id)}><Trash2 size={14}/></button>
									</div>
								</div>
							</div>
						{/each}
					</div>
				</div>
			{/each}

			{#if notes.length === 0}
				<div class="text-center py-20 opacity-60">
					<p class="text-lg">No notes in this notebook yet.</p>
					<button class="btn btn-link" onclick={createNote}>Create the first one!</button>
				</div>
			{/if}
		</div>

	{:else}
		<p>Loading notebook...</p>
	{/if}
</div>