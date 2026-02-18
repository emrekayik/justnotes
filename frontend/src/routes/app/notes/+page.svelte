<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { page } from '$app/stores'; // Import page store
	import renderMathInElement from 'katex/dist/contrib/auto-render.mjs';
	import 'katex/dist/katex.min.css';
	import TiptapEditor from '$lib/components/editor/TiptapEditor.svelte';
	import {
		Plus,
		Search,
		FileText,
		Eye,
		PenLine,
		Trash2,
		Share,
		MoreVertical,
		Calendar,
		Sigma,
		Info,
		Keyboard
	} from 'lucide-svelte';
	import {
		GetNotesForNotebook, // Changed from GetNotes
		CreateNote,
		UpdateNote,
		DeleteNote,
		SaveFileDialog,
		WriteFile
	} from '$lib/wailsjs/go/main/App';
    import { main } from '$lib/wailsjs/go/models';
	import * as htmlToImage from 'html-to-image';
	import { jsPDF } from 'jspdf';
	import TurndownService from 'turndown';

    // ... imports ...

    // Action to render math via KaTeX
    function math(node: HTMLElement) {
        // @ts-ignore
        renderMathInElement(node, {
            delimiters: [
                {left: '$$', right: '$$', display: true},
                {left: '$', right: '$', display: false},
                {left: '\\(', right: '\\)', display: false},
                {left: '\[', right: '\]', display: true}
            ],
            throwOnError: false
        });
    }

	let notes = $state([] as main.Note[]);
	let selectedNoteId = $state(null as number | null);
	let isEditing = $state(true);
	let searchQuery = $state('');
	let debounceTimer: ReturnType<typeof setTimeout>;

	const notebookId = parseInt($page.params.id); // Get notebookId from URL

	// Computed
	let selectedNote = $derived(notes.find(n => n.id === selectedNoteId));
	let filteredNotes = $derived(notes.filter(n => 
		n.title.toLowerCase().includes(searchQuery.toLowerCase()) || 
		n.content.toLowerCase().includes(searchQuery.toLowerCase())
	));

	onMount(async () => {
		await loadNotes();
	});

	async function loadNotes() {
		try {
			notes = await GetNotesForNotebook(notebookId); // Use GetNotesForNotebook
			// Sort by updated at desc
			notes.sort((a, b) => new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime());
			
			if (notes.length > 0 && selectedNoteId === null) {
				selectedNoteId = notes[0].id;
			}
		} catch (err) {
			console.error("Failed to load notes:", err);
		}
	}

	function selectNote(id: number) {
		selectedNoteId = id;
		isEditing = true; 
	}

	async function createNote() {
		try {
			// Pass notebookId to CreateNote
			const newNote = await CreateNote(notebookId, 'Untitled Note', '<p>Start writing...</p>', 'Uncategorized');
			notes = [newNote, ...notes];
			selectedNoteId = newNote.id;
			isEditing = true;
		} catch (err) {
			console.error("Failed to create note:", err);
		}
	}

	async function deleteNote(id: number, event: Event) {
		event.stopPropagation();
		if (confirm('Are you sure you want to delete this note?')) {
			try {
				await DeleteNote(id);
				notes = notes.filter(n => n.id !== id);
				if (selectedNoteId === id) {
					selectedNoteId = notes.length > 0 ? notes[0].id : null;
				}
			} catch (err) {
				console.error("Failed to delete note:", err);
			}
		}
	}

	function toggleMode() {
		isEditing = !isEditing;
	}

	
	async function handleUpdate(id: number, title: string, content: string) {
		const index = notes.findIndex(n => n.id === id);
		if (index !== -1) {
			notes[index].title = title;
			notes[index].content = content;
			notes[index].updatedAt = new Date().toISOString();
		}

		clearTimeout(debounceTimer);
		debounceTimer = setTimeout(async () => {
			try {
				// Pass existing category for now
				await UpdateNote(id, title, content, selectedNote?.category || 'Uncategorized');
			} catch (err) {
				console.error("Failed to save note:", err);
			}
		}, 1000); 
	}

	async function handleExport(format: 'pdf' | 'md') {
		if (!selectedNote) return;

		console.log(`Starting export process for format: ${format}`);

		try {
			// 1. Get save path from user
			const path = await SaveFileDialog(selectedNote.title, format);
			if (!path) {
				console.log("Export cancelled by user.");
				return;
			}

			console.log(`Saving to path: ${path}`);

			if (format === 'md') {
				const turndownService = new TurndownService();
				const markdown = turndownService.turndown(selectedNote.content);
				await WriteFile(path, markdown, false);
			} else if (format === 'pdf') {
				// Create a temporary container
				const element = document.createElement('div');
				// Use prose class for styling, relying on html-to-image's better support
				// We force a white background and specific width for consistent PDF generation
				element.className = 'prose prose-lg max-w-none bg-white text-black p-10'; 
				element.innerHTML = `<h1 class="mb-8">${selectedNote.title}</h1>` + selectedNote.content;
				
				// Position off-screen but visible to the rendering engine
				element.style.position = 'absolute';
				element.style.top = '-9999px';
				element.style.left = '0';
				element.style.width = '794px'; // A4 width at 96 DPI
				
				document.body.appendChild(element);

				try {
					console.log("Generating image from HTML...");
					// Convert to PNG data URL
					const dataUrl = await htmlToImage.toPng(element, { 
						quality: 0.95, 
						backgroundColor: '#ffffff',
						pixelRatio: 2 // Higher quality
					});
					
					console.log("Generating PDF...");
					const imgProps = new Image();
					imgProps.src = dataUrl;
					await new Promise(resolve => imgProps.onload = resolve);

					const a4Width = 794;
					const a4Height = 1123;
					const contentHeight = (imgProps.height * a4Width) / imgProps.width;
					
					const pdf = new jsPDF({
						orientation: 'portrait',
						unit: 'px',
						format: [a4Width, Math.max(a4Height, contentHeight)]
					});

					pdf.addImage(dataUrl, 'PNG', 0, 0, a4Width, contentHeight);
					
					// Get base64 without prefix
					const pdfDataUri = pdf.output('datauristring');
					const base64Data = pdfDataUri.split(',')[1];
					
					console.log("Writing PDF file...");
					await WriteFile(path, base64Data, true);
				} catch (error) {
					console.error("html-to-image error:", error);
					throw error;
				} finally {
					if (document.body.contains(element)) {
						document.body.removeChild(element);
					}
				}
			}

			alert('Note exported successfully!');
		} catch (err) {
			console.error("Export failed:", err);
			alert(`Failed to export note: ${err}`);
		}
	}
</script>

<div class="flex h-[calc(100vh-3rem)] w-full overflow-hidden bg-base-100">
	<!-- Sidebar -->
	<div class="w-72 flex-shrink-0 flex flex-col border-r border-base-200 bg-base-100">
		<div class="p-4 space-y-4">
			<div class="flex items-center justify-between px-1">
				<h2 class="text-lg font-bold opacity-80">Notes</h2>
				<button class="btn btn-sm btn-ghost btn-square rounded-lg" onclick={createNote} aria-label="Create Note">
					<Plus size={18} />
				</button>
			</div>
			
			<div class="relative">
				<Search class="absolute left-3 top-1/2 -translate-y-1/2 text-base-content/40" size={14} />
				<input 
					type="text" 
					placeholder="Search..." 
					class="input input-sm input-bordered w-full pl-9 rounded-lg bg-base-200/50 border-transparent focus:bg-base-100 focus:border-primary"
					bind:value={searchQuery}
				/>
			</div>
		</div>

		<div class="flex-1 overflow-y-auto px-2 pb-2 space-y-1">
			{#each filteredNotes as note (note.id)}
				<div 
					role="button"
					tabindex="0"
					class="w-full text-left p-3 rounded-lg transition-all duration-200 group relative cursor-pointer border border-transparent
					{selectedNoteId === note.id ? 'bg-primary/5 text-primary border-primary/10 shadow-sm' : 'hover:bg-base-200/50 text-base-content/80'}"
					onclick={() => selectNote(note.id)}
					onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') selectNote(note.id); }}
				>
					<!-- Active Indicator Bar -->
					{#if selectedNoteId === note.id}
						<div class="absolute left-0 top-3 bottom-3 w-1 bg-primary rounded-r-full"></div>
					{/if}

					<div class="pl-2">
						<div class="flex items-start justify-between w-full mb-1">
							<span class="font-semibold truncate pr-4 text-sm">{note.title || 'Untitled'}</span>
							{#if selectedNoteId === note.id}
								<div class="absolute right-2 top-2 opacity-100">
									<button class="btn btn-xs btn-square btn-ghost text-error/70 hover:bg-error/10 hover:text-error" onclick={(e) => deleteNote(note.id, e)}>
										<Trash2 size={13} />
									</button>
								</div>
							{/if}
						</div>
						<div class="text-xs opacity-50 flex items-center justify-between w-full">
							<span class="flex items-center gap-1">
								<Calendar size={10} />
								{new Date(note.updatedAt).toLocaleDateString(undefined, { month: 'short', day: 'numeric'})}
							</span>
						</div>
						<p class="text-xs opacity-60 truncate mt-1 pr-4">
							{note.content.replace(/<[^>]*>/g, '').substring(0, 40) || 'No content'}
						</p>
					</div>
				</div>
			{/each}
			
			{#if filteredNotes.length === 0}
				<div class="flex flex-col items-center justify-center py-12 text-base-content/30 gap-2">
					<FileText size={32} />
					<p class="text-sm">No notes found</p>
				</div>
			{/if}
		</div>
	</div>

	<!-- Main Editor Area -->
	<div class="flex-1 flex flex-col h-full overflow-hidden bg-base-100 relative">
		{#if selectedNote}
			<!-- Toolbar -->
			<div class="h-14 border-b border-base-200 flex items-center justify-between px-6 flex-shrink-0 bg-base-100/80 backdrop-blur-md z-10">
				<div class="flex items-center gap-2 text-xs text-base-content/50">
					<span>Last edited {new Date(selectedNote.updatedAt).toLocaleString()}</span>
                    {#if !isEditing}
                        <span class="badge badge-xs badge-neutral">Preview Mode</span>
                    {/if}
				</div>

				<div class="flex items-center gap-1">
                    <!-- Formatting Guide Dropdown -->
					<div class="dropdown dropdown-end mr-1">
						<div tabindex="0" role="button" class="btn btn-xs btn-ghost gap-1 text-base-content/60 font-normal">
							<Info size={14} />
							<span class="hidden lg:inline">Formatting</span>
						</div>
						<div tabindex="0" class="dropdown-content z-[20] card card-compact w-64 p-2 shadow-lg bg-base-100 border border-base-200 text-xs">
							<div class="card-body">
								<h3 class="font-bold flex items-center gap-2 text-primary">
									<Keyboard size={14} />
									Shortcuts & Markdown
								</h3>
								<div class="grid grid-cols-[1fr_auto] gap-y-2 gap-x-4 mt-1 opacity-80">
									<span>Heading 1</span> <kbd class="kbd kbd-xs"># + Space</kbd>
									<span>Bullet List</span> <kbd class="kbd kbd-xs">- + Space</kbd>
									<span>Quote</span> <kbd class="kbd kbd-xs">&gt; + Space</kbd>
									<span>Code Block</span> <kbd class="kbd kbd-xs">```</kbd>
									<span class="col-span-2 divider my-0"></span>
									<span class="font-semibold text-secondary flex items-center gap-1"><Sigma size={12}/> Math (LaTeX)</span>
									<span class="col-span-2 bg-base-200 p-1 rounded font-mono text-[10px]">$$ E = mc^2 $$</span>
								</div>
							</div>
						</div>
					</div>

					<button 
						class="btn btn-sm btn-ghost gap-2 font-normal"
						onclick={toggleMode}
                        title={isEditing ? "Switch to Preview" : "Switch to Edit"}
					>
						{#if isEditing}
							<Eye size={16} />
							<span class="hidden sm:inline">Preview</span>
						{:else}
							<PenLine size={16} />
							<span class="hidden sm:inline">Edit</span>
						{/if}
					</button>

					<div class="dropdown dropdown-end">
						<div tabindex="0" role="button" class="btn btn-sm btn-ghost btn-square">
							<Share size={16}/>
						</div>
						<ul class="dropdown-content z-[10] menu p-2 shadow-lg bg-base-100 rounded-box w-48 border border-base-200">
							<li><button onclick={() => handleExport('pdf')} class="gap-3"><FileText size={14}/> Export as PDF</button></li>
							<li><button onclick={() => handleExport('md')} class="gap-3"><FileText size={14}/> Export as Markdown</button></li>
						</ul>
					</div>
				</div>
			</div>

			<!-- Editor/Preview Content -->
			<div class="flex-1 overflow-y-auto">
				<div class="max-w-4xl mx-auto px-8 py-10 h-full">
					{#if isEditing}
						<input 
							type="text" 
							class="text-4xl font-bold bg-transparent border-none outline-none w-full placeholder-base-content/20 mb-6"
							value={selectedNote.title}
							oninput={(e) => handleUpdate(selectedNote!.id, e.currentTarget.value, selectedNote!.content)}
							placeholder="Untitled Note"
						/>
						<div class="min-h-[500px]">
							<TiptapEditor 
                                content={selectedNote.content}
								notes={notes}
								onNavigate={selectNote}
                                contentChange={(newContent: string) => handleUpdate(selectedNote!.id, selectedNote!.title, newContent)}
                            />
						</div>
					{:else}
                        <h1 class="text-4xl font-bold mb-6">{selectedNote.title}</h1>
						<div class="prose prose-lg max-w-none dark:prose-invert" use:math>
							{@html selectedNote.content}
						</div>
					{/if}
				</div>
			</div>
		{:else}
			<div class="flex-1 flex flex-col items-center justify-center text-base-content/20 gap-4">
                <div class="w-24 h-24 rounded-full bg-base-200/50 flex items-center justify-center">
				    <FileText size={48} />
                </div>
				<h2 class="text-xl font-medium">Select a note to start writing</h2>
                <button class="btn btn-primary btn-sm" onclick={createNote}>Create New Note</button>
			</div>
		{/if}
	</div>
</div>
