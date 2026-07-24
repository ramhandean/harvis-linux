<script lang="ts">
  import { createEventDispatcher } from 'svelte';

  export let question: string = '';
  export let options: string[] = [];

  const dispatch = createEventDispatcher<{ select: string }>();

  function handleSelect(option: string) {
    dispatch('select', option);
  }
</script>

<div class="w-full max-w-[240px] mt-2 rounded-xl bg-slate-900/95 border border-amber-500/50 p-3 shadow-xl shadow-amber-950/40 backdrop-blur-md animate-in fade-in duration-200">
  <div class="flex items-center space-x-1.5 mb-1.5 text-amber-400 font-semibold text-xs">
    <span>❓</span>
    <span>HARVIS Question</span>
  </div>
  <p class="text-xs text-slate-200 mb-2 leading-relaxed">{question}</p>

  {#if options && options.length > 0}
    <div class="flex flex-col space-y-1.5">
      {#each options as option}
        <button
          on:click={() => handleSelect(option)}
          class="w-full text-left px-2.5 py-1.5 rounded-lg bg-amber-500/10 hover:bg-amber-500/20 border border-amber-500/30 text-amber-200 text-xs transition-all hover:translate-x-0.5"
        >
          {option}
        </button>
      {/each}
    </div>
  {:else}
    <div class="flex space-x-2 mt-2">
      <button
        on:click={() => handleSelect('Yes')}
        class="flex-1 py-1 rounded-lg bg-amber-500 text-slate-950 font-bold text-xs hover:bg-amber-400"
      >
        Yes
      </button>
      <button
        on:click={() => handleSelect('No')}
        class="flex-1 py-1 rounded-lg bg-slate-800 text-slate-300 font-bold text-xs hover:bg-slate-700"
      >
        No
      </button>
    </div>
  {/if}
</div>
