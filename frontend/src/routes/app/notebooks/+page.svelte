<script lang="ts">
	import { 
		Book, 
		Plus, 
		Search, 
		MoreVertical, 
		Edit, 
		Trash2,
		FolderOpen
	} from 'lucide-svelte';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { GetNotebooks, CreateNotebook, UpdateNotebook, DeleteNotebook } from '$lib/wailsjs/go/main/App';
	import type { main } from '$lib/wailsjs/go/models';

	let notebooks = $state<main.Notebook[]>([]);
	let searchQuery = $state('');
	
	let filteredNotebooks = $derived(notebooks.filter(n => 
		n.title.toLowerCase().includes(searchQuery.toLowerCase())
	));

	onMount(async () => {
		notebooks = await GetNotebooks();
	});

	async function createNotebook() {
		const title = prompt('Enter notebook title:');
		if (title) {
			const colors = ['bg-primary', 'bg-secondary', 'bg-accent', 'bg-neutral', 'bg-info', 'bg-success', 'bg-warning', 'bg-error'];
			const randomColor = colors[Math.floor(Math.random() * colors.length)];
			
			const newNotebook = await CreateNotebook(title, randomColor);
			notebooks = [newNotebook, ...notebooks];
		}
	}

	async function deleteNotebook(id: number) {
		if (confirm('Are you sure you want to delete this notebook? All notes inside might be lost.')) {
			await DeleteNotebook(id);
			notebooks = notebooks.filter(n => n.id !== id);
		}
	}

	async function renameNotebook(id: number) {
		const notebook = notebooks.find(n => n.id === id);
		if (notebook) {
			const newTitle = prompt('Rename notebook:', notebook.title);
			if (newTitle) {
				const updatedNotebook = await UpdateNotebook(id, newTitle, notebook.color);
				notebooks = notebooks.map(n => n.id === id ? updatedNotebook : n);
			}
		}
	}

	function openNotebook(id: number) {
		goto(`/app/notebooks/${id}`);
	}
</script>

<div class="flex flex-col h-[calc(100vh-3rem)] w-full p-6 space-y-6 overflow-hidden">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
		<div>
			<h1 class="text-3xl font-bold">Notebooks</h1>
			<p class="text-base-content/60">Organize your notes into collections</p>
		</div>
		
		<div class="flex items-center gap-3 w-full sm:w-auto">
			<div class="relative flex-1 sm:w-64">
				<Search class="absolute left-3 top-1/2 -translate-y-1/2 text-base-content/40" size={18} />
				<input 
					type="text" 
					placeholder="Search notebooks..." 
					class="input input-bordered w-full pl-10"
					bind:value={searchQuery}
				/>
			</div>
			<button class="btn btn-primary gap-2" onclick={createNotebook}>
				<Plus size={20} />
				<span class="hidden sm:inline">New Notebook</span>
			</button>
		</div>
	</div>

	<!-- Grid -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6 overflow-y-auto pb-6 pr-2">
		{#each filteredNotebooks as notebook (notebook.id)}
			<div class="card bg-base-100 shadow-lg border border-base-200 group hover:shadow-xl transition-all duration-300 hover:-translate-y-1">
				<!-- Cover Area -->
				<div class="h-24 {notebook.color} opacity-80 relative overflow-hidden">
                    <div class="absolute inset-0 bg-gradient-to-t from-black/20 to-transparent"></div>
                    <Book class="absolute bottom-3 left-4 text-white/90 drop-shadow-md" size={32} />
				</div>
				
				<div class="card-body p-4">
					<div class="flex items-start justify-between">
						<div>
							<h2 class="card-title text-lg">{notebook.title}</h2>
							<p class="text-xs text-base-content/50 mt-1">Updated {new Date(notebook.updatedAt).toLocaleDateString()}</p>
						</div>
						
						<div class="dropdown dropdown-end">
							<div tabindex="0" role="button" class="btn btn-ghost btn-xs btn-square opacity-0 group-hover:opacity-100 transition-opacity">
								<MoreVertical size={16} />
							</div>
							<ul tabindex="0" class="dropdown-content z-[1] menu p-2 shadow bg-base-100 rounded-box w-40 border border-base-200">
								<li><button onclick={() => renameNotebook(notebook.id)}><Edit size={14}/> Rename</button></li>
								<li><button class="text-error" onclick={() => deleteNotebook(notebook.id)}><Trash2 size={14}/> Delete</button></li>
							</ul>
						</div>
					</div>
					
					<div class="flex items-center justify-between mt-4">
						<div class="badge badge-ghost gap-1 text-xs">
							<FolderOpen size={12} />
							{0} notes
						</div>
						<button class="btn btn-sm btn-ghost text-primary text-xs" onclick={() => openNotebook(notebook.id)}>Open</button>
					</div>
				</div>
			</div>
		{/each}

        {#if filteredNotebooks.length === 0}
            <div class="col-span-full flex flex-col items-center justify-center py-20 opacity-50">
                <Book size={64} strokeWidth={1} />
                <p class="mt-4 text-lg">No notebooks found</p>
                <button class="btn btn-link" onclick={createNotebook}>Create one?</button>
            </div>
        {/if}
	</div>
</div>