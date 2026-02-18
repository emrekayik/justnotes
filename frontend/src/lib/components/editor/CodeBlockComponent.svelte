<script lang="ts">
	import { NodeViewWrapper, NodeViewContent } from 'svelte-tiptap';
	import type { NodeViewProps } from 'svelte-tiptap';

	let { node, updateAttributes, extension } = $props<NodeViewProps>();

	// Lowlight tarafından desteklenen ve listelemek istediğimiz diller
	// extension.options.lowlight.listLanguages() tüm dilleri döndürür
	const languages = extension.options.lowlight.listLanguages().sort();

	let selectedLanguage = $derived(node.attrs.language || 'auto');
</script>

<NodeViewWrapper class="code-block relative group my-4 rounded-lg overflow-hidden border border-base-300 bg-[#0d1117]">
	<div class="flex items-center justify-between px-3 py-2 bg-[#161b22] border-b border-base-300/10 text-xs text-gray-400 select-none">
		<span class="font-mono">Code</span>
		<select
			contenteditable="false"
			class="select select-xs select-ghost h-6 min-h-0 bg-transparent border-none focus:outline-none text-gray-400 hover:text-gray-200 font-mono"
			value={selectedLanguage}
			onchange={(event) => updateAttributes({ language: event.currentTarget.value })}
		>
			<option value="auto">auto</option>
			<option disabled>---</option>
			{#each languages as lang}
				<option value={lang}>{lang}</option>
			{/each}
		</select>
	</div>
	<pre class="!m-0 !p-4 !bg-transparent overflow-x-auto"><NodeViewContent as="code" /></pre>
</NodeViewWrapper>

<style>
    /* Prevent ProseMirror from handling select clicks weirdly */
    select {
        -webkit-appearance: none;
        -moz-appearance: none;
        appearance: none;
        cursor: pointer;
    }
</style>