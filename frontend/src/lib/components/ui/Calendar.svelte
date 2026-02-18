<script lang="ts">
    import "cally";
</script>
<div class="cally bg-base-100 border border-base-300 rounded-box">
  <calendar-date >
    <span slot="previous">
      <svg aria-label="Previous" class="fill-current size-4" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
        <path fill="currentColor" d="M15.75 19.5 8.25 12l7.5-7.5"></path>
      </svg>
    </span>
    <span slot="next">
      <svg aria-label="Next" class="fill-current size-4" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
        <path fill="currentColor" d="m8.25 4.5 7.5 7.5-7.5 7.5"></path>
      </svg>
    </span>
    <calendar-month></calendar-month>
  </calendar-date>
</div>


<style>
    calendar-date {
        --cally-primary: var(--p);
        --cally-secondary: var(--s);
        --cally-accent: var(--a);
        --cally-neutral: var(--b3);
        --cally-base-100: var(--b1);
        --cally-info: var(--info);
        --cally-success: var(--success);
        --cally-warning: var(--warning);
        --cally-error: var(--error);
    }
</style>