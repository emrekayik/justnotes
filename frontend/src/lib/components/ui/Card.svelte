<script lang="ts">
  export let img: string;
  export let title: string;
  export let description: string;
  export let className: string;
  export let href: string;
  export const getName = () => title;
</script>

<div class={`card lg:card-side bg-base-100 shadow-sm ${className}`}>
  <figure>
    <img
      src={img}
      alt="Album" />
  </figure>
  <div class="card-body">
    <h2 class="card-title">{title}</h2>
    <p>{description}</p>
    <div class="card-actions justify-end">
      <a href={href} class="btn btn-primary">Listen</a>
    </div>
  </div>
</div>