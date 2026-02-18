<script lang="ts">
	import { t, locale } from 'svelte-i18n';
	import { Globe, Check } from 'lucide-svelte';

	function setLocale(newLocale: string) {
		locale.set(newLocale);
	}
</script>

<div class="container mx-auto p-6 max-w-2xl">
	<h1 class="text-3xl font-bold mb-8">{$t('settings.title')}</h1>

	<!-- General Settings Section -->
	<div class="mb-8">
		<h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
			<Globe size={20} />
			{$t('settings.general')}
		</h2>
		
		<div class="card bg-base-100 shadow-xl border border-base-200">
			<div class="card-body p-0">
				<!-- Language Setting -->
				<div class="p-6">
					<h3 class="font-medium mb-4">{$t('settings.language')}</h3>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<button
							class="btn h-auto py-4 flex flex-col items-center gap-2 {$locale === 'en' ? 'btn-primary' : 'btn-outline border-base-300'}"
							on:click={() => setLocale('en')}
						>
							<span class="text-2xl">🇺🇸</span>
							<span>{$t('settings.language_en')}</span>
							{#if $locale === 'en'}
								<div class="badge badge-sm badge-success gap-1 absolute top-2 right-2">
									<Check size={10} /> Active
								</div>
							{/if}
						</button>

						<button
							class="btn h-auto py-4 flex flex-col items-center gap-2 {$locale === 'tr' ? 'btn-primary' : 'btn-outline border-base-300'}"
							on:click={() => setLocale('tr')}
						>
							<span class="text-2xl">🇹🇷</span>
							<span>{$t('settings.language_tr')}</span>
							{#if $locale === 'tr'}
								<div class="badge badge-sm badge-success gap-1 absolute top-2 right-2">
									<Check size={10} /> Aktif
								</div>
							{/if}
						</button>
					</div>
				</div>
			</div>
		</div>
	</div>
</div>