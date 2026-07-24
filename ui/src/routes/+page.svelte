<script lang="ts">
  import { onMount } from 'svelte';
  import { daemon, type DaemonStoreState } from '$lib/stores/daemon';
  import Orb from '$lib/components/Orb.svelte';
  import PromptInput from '$lib/components/PromptInput.svelte';
  import QuestionCard from '$lib/components/QuestionCard.svelte';
  import Dashboard from '$lib/components/Dashboard.svelte';

  let state: DaemonStoreState;
  let showPrompt: boolean = false;
  let showDashboard: boolean = false;

  daemon.subscribe((val) => {
    state = val;
  });

  onMount(() => {
    daemon.connect();
  });

  function togglePrompt() {
    showPrompt = !showPrompt;
  }

  async function openDashboard() {
    showDashboard = true;
    try {
      const { getCurrentWindow, LogicalSize } = await import('@tauri-apps/api/window');
      await getCurrentWindow().setSize(new LogicalSize(700, 600));
    } catch {}
  }

  async function closeDashboard() {
    showDashboard = false;
    try {
      const { getCurrentWindow, LogicalSize } = await import('@tauri-apps/api/window');
      await getCurrentWindow().setSize(new LogicalSize(260, 320));
    } catch {}
  }

  function handlePromptSubmit(event: CustomEvent<string>) {
    daemon.sendTextPrompt(event.detail);
    showPrompt = false;
  }

  function handleClarificationSelect(event: CustomEvent<string>) {
    daemon.sendClarificationReply(event.detail);
  }
</script>

<main class="w-full h-screen flex flex-col items-center justify-start p-2 select-none overflow-hidden relative">
  <!-- Top Right Settings Trigger Button -->
  <div class="absolute top-2 right-2 z-20">
    <button
      on:click={openDashboard}
      class="p-1.5 rounded-full bg-slate-900/80 hover:bg-cyan-500/20 border border-slate-700 hover:border-cyan-400 text-slate-300 hover:text-cyan-300 text-xs transition-all shadow-md backdrop-blur-md"
      title="Open Futuristic AI Control Center & Setup"
    >
      ⚙️
    </button>
  </div>

  <!-- Core Orb Animated Widget -->
  <Orb
    state={state?.state || 'IDLE'}
    connected={state?.connected || false}
    onDoubleClick={togglePrompt}
  />

  <!-- Interactive Dynamic Text Prompt Input -->
  <PromptInput
    visible={showPrompt}
    on:submit={handlePromptSubmit}
    on:cancel={() => (showPrompt = false)}
  />

  <!-- Floating Question Card for Clarification Mode -->
  {#if state?.clarification}
    <QuestionCard
      question={state.clarification.question}
      options={state.clarification.options}
      on:select={handleClarificationSelect}
    />
  {/if}

  <!-- Action Log & Streaming Status Indicator -->
  {#if state?.lastAction || state?.streamingToken || state?.speechText}
    <div class="mt-2 w-full max-w-[240px] px-2.5 py-1.5 rounded-xl bg-slate-950/80 border border-white/10 text-[11px] backdrop-blur-md text-slate-300 shadow-md animate-in fade-in">
      {#if state.speechText}
        <div class="text-cyan-400 font-medium truncate">🗣️ "{state.speechText}"</div>
      {/if}
      {#if state.lastAction}
        <div class="text-emerald-400 font-medium truncate mt-0.5">⚡ {state.lastAction}: {state.actionDetail}</div>
      {/if}
      {#if state.streamingToken}
        <div class="text-amber-300 font-mono text-[10px] truncate mt-0.5">💭 {state.streamingToken}</div>
      {/if}
    </div>
  {/if}

  <!-- Error Toast -->
  {#if state?.error}
    <div class="mt-2 w-full max-w-[240px] px-2.5 py-1.5 rounded-xl bg-red-950/90 border border-red-500/50 text-[11px] text-red-200 backdrop-blur-md shadow-md animate-in fade-in">
      ⚠️ {state.error}
    </div>
  {/if}

  <!-- Futuristic AI Setup & Control Center Dashboard Overlay -->
  {#if showDashboard}
    <Dashboard
      config={state?.config}
      isTestingLLM={state?.isTestingLLM}
      testResult={state?.configTestResult}
      saveResult={state?.configSaveResult}
      on:close={closeDashboard}
    />
  {/if}
</main>
