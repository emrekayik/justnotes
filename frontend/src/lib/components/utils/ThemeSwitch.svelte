<script lang="ts">
  import { theme } from '$lib/theme.svelte';
</script>

<select bind:value={theme.value}>
  <option value="system">System</option>
  <option value="light">Light</option>
  <option value="dark">Dark</option>
</select>