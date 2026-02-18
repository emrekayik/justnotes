<div class="mx-auto grid max-w-7xl grid-cols-1 gap-4 md:auto-rows-[18rem] md:grid-cols-3">
	<div
		class="group/bento shadow-input row-span-1 flex flex-col justify-between space-y-4 rounded-xl border border-transparent bg-white p-4 transition duration-200 hover:shadow-xl dark:border-white/[0.2] dark:bg-black dark:shadow-none"
	>
		<slot name="header" />
		<div class="transition duration-200 group-hover/bento:translate-x-2">
			<slot name="icon" />
			<div class="mt-2 mb-2 font-sans font-bold text-neutral-600 dark:text-neutral-200">deneme</div>
			<div class="font-sans text-xs font-normal text-neutral-600 dark:text-neutral-300">1 2 3</div>
		</div>
	</div>
	<div
		class="group/bento shadow-input row-span-1 flex flex-col justify-between space-y-4 rounded-xl border border-transparent bg-white p-4 transition duration-200 hover:shadow-xl dark:border-white/[0.2] dark:bg-black dark:shadow-none"
	>
		<slot name="header" />
		<div class="transition duration-200 group-hover/bento:translate-x-2">
			<slot name="icon" />
			<div class="mt-2 mb-2 font-sans font-bold text-neutral-600 dark:text-neutral-200">
				deneme2
			</div>
			<div class="font-sans text-xs font-normal text-neutral-600 dark:text-neutral-300">
				1 2 3 4
			</div>
		</div>
	</div>
	<div
		class="group/bento shadow-input row-span-1 flex flex-col justify-between space-y-4 rounded-xl border border-transparent bg-white p-4 transition duration-200 hover:shadow-xl dark:border-white/[0.2] dark:bg-black dark:shadow-none"
	>
		<slot name="header" />
		<div class="transition duration-200 group-hover/bento:translate-x-2">
			<slot name="icon" />
			<div class="mt-2 mb-2 font-sans font-bold text-neutral-600 dark:text-neutral-200">
				deneme 3
			</div>
			<div class="font-sans text-xs font-normal text-neutral-600 dark:text-neutral-300">1 2 3</div>
		</div>
	</div>
</div>
