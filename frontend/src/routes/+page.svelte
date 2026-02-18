<script lang="ts">
	import Chart from '$lib/components/dashboard/Chart.svelte';
	import {
		BookOpen,
		CheckSquare,
		Clock,
		FileText,
		Activity,
		PieChart
	} from 'lucide-svelte';
	import { t } from 'svelte-i18n';

	// Mock Data for Charts
	const activityData = {
		labels: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'],
		datasets: [
			{
				label: 'Notes Created',
				data: [12, 19, 3, 5, 2, 3, 10],
				borderColor: '#6366f1', // Indigo
				backgroundColor: 'rgba(99, 102, 241, 0.2)',
				tension: 0.4,
				fill: true
			},
			{
				label: 'Tasks Completed',
				data: [8, 11, 13, 8, 15, 12, 14],
				borderColor: '#10b981', // Emerald
				backgroundColor: 'rgba(16, 185, 129, 0.2)',
				tension: 0.4,
				fill: true
			}
		]
	};

	const categoryData = {
		labels: ['Personal', 'Work', 'Ideas', 'Projects'],
		datasets: [
			{
				data: [30, 50, 20, 40],
				backgroundColor: [
					'#f43f5e', // Rose
					'#3b82f6', // Blue
					'#eab308', // Yellow
					'#8b5cf6' // Violet
				],
				borderWidth: 0
			}
		]
	};

	const activityOptions = {
		responsive: true,
		maintainAspectRatio: false,
		plugins: {
			legend: {
				position: 'top' as const
			},
			title: {
				display: false
			}
		},
		scales: {
			y: {
				beginAtZero: true,
				grid: {
					display: true,
					color: 'rgba(0,0,0,0.05)'
				}
			},
			x: {
				grid: {
					display: false
				}
			}
		}
	};

	const categoryOptions = {
		responsive: true,
		maintainAspectRatio: false,
		plugins: {
			legend: {
				position: 'right' as const
			}
		},
		cutout: '70%'
	};
</script>

<div class="h-full w-full space-y-6 overflow-y-auto p-4 md:p-6">
	<!-- Header -->
	<header class="flex items-center justify-between" data-wails-drag="start">
		<div>
			<h1
				class="from-primary to-secondary bg-gradient-to-r bg-clip-text text-3xl font-bold text-transparent"
			>
				{$t('dashboard.title')}
			</h1>
			<p class="text-base-content/60">{$t('dashboard.welcome')}</p>
		</div>
		<div class="hidden text-right sm:block">
			<p class="font-mono text-2xl">
				{new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
			</p>
			<p class="text-sm opacity-70">
				{new Date().toLocaleDateString(undefined, {
					weekday: 'long',
					month: 'long',
					day: 'numeric'
				})}
			</p>
		</div>
	</header>

	<!-- Quick Actions Grid -->
	<h3 class="mb-4 text-xl font-bold">{$t('dashboard.quick_actions')}</h3>
	<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
		<a
			href="/app/notes"
			class="card bg-base-100 border-base-200 group border shadow-lg transition-all duration-200 hover:scale-[1.02] hover:shadow-2xl"
		>
			<div class="card-body flex flex-row items-center gap-4">
				<div
					class="bg-primary/10 text-primary group-hover:bg-primary group-hover:text-primary-content rounded-xl p-3 transition-colors"
				>
					<FileText size={24} />
				</div>
				<div>
					<h2 class="card-title text-base">{$t('navigation.notes')}</h2>
					<p class="text-base-content/60 text-xs">{$t('navigation.create_edit')}</p>
				</div>
			</div>
		</a>

		<a
			href="/app/notebooks"
			class="card bg-base-100 border-base-200 group border shadow-lg transition-all duration-200 hover:scale-[1.02] hover:shadow-2xl"
		>
			<div class="card-body flex flex-row items-center gap-4">
				<div
					class="bg-secondary/10 text-secondary group-hover:bg-secondary group-hover:text-secondary-content rounded-xl p-3 transition-colors"
				>
					<BookOpen size={24} />
				</div>
				<div>
					<h2 class="card-title text-base">{$t('navigation.notebooks')}</h2>
					<p class="text-base-content/60 text-xs">{$t('navigation.organize_content')}</p>
				</div>
			</div>
		</a>

		<a
			href="/app/todos"
			class="card bg-base-100 border-base-200 group border shadow-lg transition-all duration-200 hover:scale-[1.02] hover:shadow-2xl"
		>
			<div class="card-body flex flex-row items-center gap-4">
				<div
					class="bg-accent/10 text-accent group-hover:bg-accent group-hover:text-accent-content rounded-xl p-3 transition-colors"
				>
					<CheckSquare size={24} />
				</div>
				<div>
					<h2 class="card-title text-base">{$t('navigation.todos')}</h2>
					<p class="text-base-content/60 text-xs">{$t('navigation.manage_tasks')}</p>
				</div>
			</div>
		</a>

		<a
			href="/app/timer"
			class="card bg-base-100 border-base-200 group border shadow-lg transition-all duration-200 hover:scale-[1.02] hover:shadow-2xl"
		>
			<div class="card-body flex flex-row items-center gap-4">
				<div
					class="bg-neutral/10 text-neutral group-hover:bg-neutral group-hover:text-neutral-content rounded-xl p-3 transition-colors"
				>
					<Clock size={24} />
				</div>
				<div>
					<h2 class="card-title text-base">{$t('navigation.timer')}</h2>
					<p class="text-base-content/60 text-xs">{$t('navigation.pomodoro_focus')}</p>
				</div>
			</div>
		</a>
	</div>

	<div class="divider text-xl font-bold">{$t('dashboard.metrics_divider')}</div>
	<h3 class="mb-4 mt-4 text-xl font-bold">{$t('dashboard.current_metrics')}</h3>

	<!-- Stats Stats -->
	<div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-4">
		<div class="stats bg-base-100 border-base-200 border shadow transition-all duration-200 hover:scale-[1.02] hover:shadow-xl">
			<div class="stat">
				<div class="stat-figure text-primary">
					<FileText size={32} />
				</div>
				<div class="stat-title">{$t('stats.total_notes_title')}</div>
				<div class="stat-value text-primary">142</div>
				<div class="stat-desc truncate" title={$t('stats.total_notes_desc', { values: { count: 21 } })}>
					{$t('stats.total_notes_desc', { values: { count: 21 } })}
				</div>
			</div>
		</div>

		<div class="stats bg-base-100 border-base-200 border shadow transition-all duration-200 hover:scale-[1.02] hover:shadow-xl">
			<div class="stat">
				<div class="stat-figure text-secondary">
					<CheckSquare size={32} />
				</div>
				<div class="stat-title">{$t('stats.active_tasks_title')}</div>
				<div class="stat-value text-secondary">24</div>
				<div class="stat-desc truncate" title={$t('stats.active_tasks_desc', { values: { count: 5 } })}>
					{$t('stats.active_tasks_desc', { values: { count: 5 } })}
				</div>
			</div>
		</div>

		<div class="stats bg-base-100 border-base-200 border shadow transition-all duration-200 hover:scale-[1.02] hover:shadow-xl">
			<div class="stat">
				<div class="stat-figure text-accent">
					<Clock size={32} />
				</div>
				<div class="stat-title">{$t('stats.focus_time_title')}</div>
				<div class="stat-value text-accent">12h</div>
				<div class="stat-desc truncate" title={$t('stats.focus_time_desc')}>{$t('stats.focus_time_desc')}</div>
			</div>
		</div>

		<div class="stats bg-base-100 border-base-200 border shadow transition-all duration-200 hover:scale-[1.02] hover:shadow-xl">
			<div class="stat">
				<div class="stat-figure text-info">
					<BookOpen size={32} />
				</div>
				<div class="stat-title">{$t('stats.notebooks_title')}</div>
				<div class="stat-value text-info">8</div>
				<div class="stat-desc truncate" title={$t('stats.notebooks_desc', { values: { count: 3 } })}>
					{$t('stats.notebooks_desc', { values: { count: 3 } })}
				</div>
			</div>
		</div>
	</div>

	<!-- Charts Section -->
	<div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
		<!-- Main Activity Chart -->
		<div class="card bg-base-100 border-base-200 border shadow-xl lg:col-span-2">
			<div class="card-body">
				<h2 class="card-title flex items-center gap-2">
					<Activity size={20} class="text-primary" />
					{$t('dashboard.activity_overview')}
				</h2>
				<div class="mt-4 h-64 w-full">
					<Chart type="line" data={activityData} options={activityOptions} />
				</div>
			</div>
		</div>

		<!-- Category Distribution -->
		<div class="card bg-base-100 border-base-200 border shadow-xl">
			<div class="card-body">
				<h2 class="card-title flex items-center gap-2">
					<PieChart size={20} class="text-secondary" />
					{$t('dashboard.categories')}
				</h2>
				<div class="mt-4 flex h-64 w-full items-center justify-center">
					<Chart type="doughnut" data={categoryData} options={categoryOptions} />
				</div>
			</div>
		</div>
	</div>
</div>