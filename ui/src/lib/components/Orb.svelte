<script lang="ts">
  import type { DaemonState } from '$lib/stores/daemon';

  export let state: DaemonState = 'IDLE';
  export let connected: boolean = false;
  export let onDoubleClick: () => void = () => {};

  // Dragging support for Tauri window
  async function startDrag() {
    try {
      const { getCurrentWindow } = await import('@tauri-apps/api/window');
      await getCurrentWindow().startDragging();
    } catch {
      // Ignore if running in pure browser
    }
  }

  function handleDblClick() {
    onDoubleClick();
  }
</script>

<div
  class="relative flex flex-col items-center justify-center cursor-grab active:cursor-grabbing group"
  on:mousedown={startDrag}
  on:dblclick={handleDblClick}
  role="button"
  tabindex="0"
>
  <!-- Outer Glow Aura -->
  <div class="relative w-36 h-36 flex items-center justify-center">

    <!-- IDLE State (Breathing Cyan) -->
    {#if state === 'IDLE'}
      <div class="absolute inset-0 rounded-full bg-cyan-500/20 blur-xl animate-orb-idle"></div>
      <div class="absolute w-32 h-32 rounded-full border-2 border-cyan-400/50 animate-orb-idle"></div>
      <div class="w-24 h-24 rounded-full bg-gradient-to-tr from-cyan-600 via-teal-400 to-emerald-300 shadow-lg shadow-cyan-500/50 flex items-center justify-center animate-orb-idle">
        <div class="w-12 h-12 rounded-full bg-cyan-950/60 backdrop-blur-sm border border-cyan-300/40"></div>
      </div>

    <!-- LISTENING State (Pulsating Green) -->
    {:else if state === 'LISTENING'}
      <div class="absolute inset-0 rounded-full bg-emerald-500/30 blur-2xl animate-orb-listening"></div>
      <div class="absolute w-36 h-36 rounded-full border-2 border-emerald-400/80 animate-ping"></div>
      <div class="w-24 h-24 rounded-full bg-gradient-to-tr from-emerald-600 via-green-400 to-lime-300 shadow-lg shadow-emerald-500/60 flex items-center justify-center">
        <!-- Audio equalizer bars representation -->
        <div class="flex items-center space-x-1">
          <div class="w-1.5 h-6 bg-emerald-100 rounded-full animate-bounce" style="animation-delay: 0.1s"></div>
          <div class="w-1.5 h-10 bg-emerald-100 rounded-full animate-bounce" style="animation-delay: 0.25s"></div>
          <div class="w-1.5 h-7 bg-emerald-100 rounded-full animate-bounce" style="animation-delay: 0.4s"></div>
        </div>
      </div>

    <!-- THINKING State (Amber Fast Rotation) -->
    {:else if state === 'THINKING'}
      <div class="absolute inset-0 rounded-full bg-amber-500/30 blur-xl animate-pulse"></div>
      <div class="absolute w-32 h-32 rounded-full border-2 border-dashed border-amber-400 animate-orb-spin"></div>
      <div class="w-24 h-24 rounded-full bg-gradient-to-tr from-amber-600 via-orange-400 to-yellow-300 shadow-lg shadow-amber-500/60 flex items-center justify-center">
        <div class="w-10 h-10 rounded-full border-2 border-amber-100 border-t-transparent animate-spin"></div>
      </div>

    <!-- WORKING State (Hot-Pink Laser Scan) -->
    {:else if state === 'WORKING'}
      <div class="absolute inset-0 rounded-full bg-pink-500/30 blur-xl"></div>
      <div class="relative w-24 h-24 rounded-full bg-gradient-to-tr from-pink-600 via-rose-500 to-purple-400 shadow-lg shadow-pink-500/60 overflow-hidden flex items-center justify-center">
        <!-- Laser Scan Line -->
        <div class="absolute inset-x-0 h-1 bg-white shadow-lg shadow-white animate-laser"></div>
        <div class="w-10 h-10 rounded-full bg-pink-950/70 backdrop-blur-sm border border-pink-300/40"></div>
      </div>

    <!-- TERMINATED State (Grey Off) -->
    {:else}
      <div class="w-24 h-24 rounded-full bg-gray-700/60 border border-gray-600 flex items-center justify-center shadow-inner">
        <div class="w-8 h-8 rounded-full bg-gray-800 border border-gray-500"></div>
      </div>
    {/if}

    <!-- Connected indicator dot -->
    <div class="absolute bottom-1 right-1 w-3.5 h-3.5 rounded-full border-2 border-slate-900 {connected ? 'bg-emerald-400 shadow-sm shadow-emerald-400' : 'bg-red-500'}"></div>
  </div>

  <!-- State Badge Label -->
  <div class="mt-2 px-2.5 py-0.5 rounded-full text-[10px] font-semibold tracking-wider uppercase backdrop-blur-md bg-slate-950/80 border border-white/10 text-slate-200 shadow-sm">
    {state}
  </div>
</div>
