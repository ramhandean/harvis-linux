<script lang="ts">
  import { createEventDispatcher } from 'svelte';

  export let visible: boolean = false;
  let text: string = '';
  const dispatch = createEventDispatcher<{ submit: string; cancel: void }>();

  function handleSubmit() {
    if (text.trim()) {
      dispatch('submit', text.trim());
      text = '';
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter') {
      e.preventDefault();
      handleSubmit();
    } else if (e.key === 'Escape') {
      dispatch('cancel');
    }
  }
</script>

{#if visible}
  <div class="w-full max-w-[240px] mt-2 animate-in fade-in slide-in-from-bottom-2 duration-200">
    <div class="relative flex items-center rounded-xl bg-slate-900/90 border border-cyan-500/40 p-1.5 shadow-xl shadow-cyan-950/40 backdrop-blur-md">
      <input
        type="text"
        bind:value={text}
        on:keydown={handleKeydown}
        placeholder="Type command..."
        class="w-full bg-transparent px-2.5 py-1 text-xs text-slate-100 placeholder-slate-400 focus:outline-none"
        autofocus
      />
      <button
        on:click={handleSubmit}
        class="p-1 rounded-lg bg-cyan-500 text-slate-950 hover:bg-cyan-400 font-bold transition-all text-xs flex items-center justify-center shrink-0 ml-1"
        title="Send Prompt"
      >
        ➔
      </button>
    </div>
  </div>
{/if}
