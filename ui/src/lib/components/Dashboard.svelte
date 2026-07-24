<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import { daemon, type ConfigData, type LLMConfigData } from '$lib/stores/daemon';

  export let config: ConfigData | null = null;
  export let isTestingLLM: boolean = false;
  export let testResult: any = null;
  export let saveResult: any = null;

  const dispatch = createEventDispatcher<{ close: void }>();

  // Local state form editable copies
  let provider = 'groq';
  let apiKey = '';
  let model = 'llama-3.3-70b-versatile';
  let baseURL = '';
  let temperature = 0.3;
  let maxTokens = 4096;
  let systemPrompt = '';
  let timeoutSeconds = 120;
  let customHeadersText = '';

  let displayServer = 'x11';
  let wakeWord = 'hey harvis';
  let ttsEngine = 'espeak-ng';
  let atspiDepthLimit = 5;

  let activeTab: 'llm' | 'system' | 'telemetry' = 'llm';

  // Load from props when config arrives
  $: if (config) {
    provider = config.llm?.provider || 'groq';
    apiKey = config.llm?.api_key || '';
    model = config.llm?.model || 'llama-3.3-70b-versatile';
    baseURL = config.llm?.base_url || '';
    temperature = config.llm?.temperature ?? 0.3;
    maxTokens = config.llm?.max_tokens ?? 4096;
    systemPrompt = config.llm?.system_prompt || '';
    timeoutSeconds = config.llm?.timeout_seconds ?? 120;

    if (config.llm?.custom_headers) {
      customHeadersText = Object.entries(config.llm.custom_headers)
        .map(([k, v]) => `${k}: ${v}`)
        .join('\n');
    }

    displayServer = config.perception?.display_server || 'x11';
    wakeWord = config.voice?.wake_word || 'hey harvis';
    ttsEngine = config.voice?.tts_engine || 'espeak-ng';
    atspiDepthLimit = config.perception?.atspi_depth_limit ?? 5;
  }

  function handleProviderSelect(p: string) {
    provider = p;
    if (p === 'groq') {
      model = 'llama-3.3-70b-versatile';
      baseURL = 'https://api.groq.com/openai/v1';
    } else if (p === 'openai') {
      model = 'gpt-4o';
      baseURL = 'https://api.openai.com/v1';
    } else if (p === 'ollama') {
      model = 'qwen2.5-coder:7b';
      baseURL = 'http://localhost:11434/v1';
    } else if (p === 'openrouter') {
      model = 'anthropic/claude-3.5-sonnet';
      baseURL = 'https://openrouter.ai/api/v1';
    } else if (p === 'custom') {
      if (!baseURL) baseURL = 'http://localhost:1234/v1';
    }
  }

  function parseCustomHeaders(): Record<string, string> {
    const res: Record<string, string> = {};
    if (!customHeadersText.trim()) return res;
    const lines = customHeadersText.split('\n');
    for (const line of lines) {
      const idx = line.indexOf(':');
      if (idx > 0) {
        const k = line.substring(0, idx).trim();
        const v = line.substring(idx + 1).trim();
        if (k && v) res[k] = v;
      }
    }
    return res;
  }

  function handleTestConnection() {
    const payload: LLMConfigData = {
      provider,
      api_key: apiKey,
      model,
      max_tokens: maxTokens,
      temperature,
      base_url: baseURL,
      custom_headers: parseCustomHeaders(),
      system_prompt: systemPrompt,
      timeout_seconds: timeoutSeconds,
    };
    daemon.testLLM(payload);
  }

  function handleSaveConfig() {
    if (!config) return;
    const updated: ConfigData = {
      daemon: config.daemon,
      llm: {
        provider,
        api_key: apiKey,
        model,
        max_tokens: maxTokens,
        temperature,
        base_url: baseURL,
        custom_headers: parseCustomHeaders(),
        system_prompt: systemPrompt,
        timeout_seconds: timeoutSeconds,
      },
      voice: {
        ...config.voice,
        wake_word: wakeWord,
        tts_engine: ttsEngine,
      },
      perception: {
        ...config.perception,
        display_server: displayServer,
        atspi_depth_limit: atspiDepthLimit,
      },
    };
    daemon.saveConfig(updated);
  }
</script>

<div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/85 backdrop-blur-xl animate-in fade-in duration-300 overflow-y-auto">
  <!-- Futuristic Cyber Container -->
  <div class="w-full max-w-2xl bg-slate-900/90 border border-cyan-500/30 rounded-2xl shadow-2xl shadow-cyan-950/80 overflow-hidden flex flex-col my-auto border-t-cyan-400">
    
    <!-- Header Bar -->
    <div class="flex items-center justify-between px-6 py-4 border-b border-cyan-500/20 bg-slate-950/50">
      <div class="flex items-center space-x-3">
        <div class="w-3 h-3 rounded-full bg-cyan-400 animate-ping"></div>
        <h2 class="text-base font-bold tracking-wider text-cyan-300 uppercase flex items-center gap-2">
          <span>⚡ HARVIS AI Control Center</span>
        </h2>
      </div>
      <button
        on:click={() => dispatch('close')}
        class="px-3 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-300 text-xs font-semibold transition-all border border-slate-700"
      >
        ✕ Close HUD
      </button>
    </div>

    <!-- Navigation Tabs -->
    <div class="flex border-b border-slate-800 bg-slate-950/30 px-6 pt-2 space-x-2">
      <button
        on:click={() => (activeTab = 'llm')}
        class="px-4 py-2 text-xs font-semibold rounded-t-lg transition-all border-b-2 {activeTab === 'llm' ? 'border-cyan-400 text-cyan-300 bg-slate-900/80' : 'border-transparent text-slate-400 hover:text-slate-200'}"
      >
        🤖 LLM Setup
      </button>
      <button
        on:click={() => (activeTab = 'system')}
        class="px-4 py-2 text-xs font-semibold rounded-t-lg transition-all border-b-2 {activeTab === 'system' ? 'border-cyan-400 text-cyan-300 bg-slate-900/80' : 'border-transparent text-slate-400 hover:text-slate-200'}"
      >
        🖥️ Perception & Voice
      </button>
    </div>

    <!-- Content Panel -->
    <div class="p-6 space-y-6 max-h-[70vh] overflow-y-auto">
      {#if activeTab === 'llm'}
        <!-- Provider Selector Cards -->
        <div>
          <label class="block text-xs font-semibold text-slate-300 uppercase tracking-wider mb-2">Select LLM Engine</label>
          <div class="grid grid-cols-5 gap-2">
            {#each ['groq', 'openai', 'ollama', 'openrouter', 'custom'] as p}
              <button
                type="button"
                on:click={() => handleProviderSelect(p)}
                class="flex flex-col items-center justify-center p-2.5 rounded-xl border text-xs font-bold capitalize transition-all {provider === p ? 'border-cyan-400 bg-cyan-500/20 text-cyan-200 shadow-md shadow-cyan-950' : 'border-slate-800 bg-slate-950/40 text-slate-400 hover:border-slate-700 hover:text-slate-200'}"
              >
                <span class="text-base mb-1">
                  {#if p === 'groq'}⚡{:else if p === 'openai'}🧠{:else if p === 'ollama'}🦙{:else if p === 'openrouter'}🌐{:else}⚙️{/if}
                </span>
                {p}
              </button>
            {/each}
          </div>
        </div>

        <!-- Form Inputs Grid -->
        <div class="grid grid-cols-2 gap-4">
          <!-- API Key -->
          <div>
            <label class="block text-xs text-slate-400 mb-1">API Key</label>
            <input
              type="password"
              bind:value={apiKey}
              placeholder={provider === 'ollama' ? 'Optional for local' : 'Enter API Key (sk-...)'}
              class="w-full bg-slate-950/80 border border-slate-800 rounded-xl px-3 py-2 text-xs text-slate-100 placeholder-slate-600 focus:outline-none focus:border-cyan-500"
            />
          </div>

          <!-- Model Name -->
          <div>
            <label class="block text-xs text-slate-400 mb-1">Model Name</label>
            <input
              type="text"
              bind:value={model}
              placeholder="e.g. llama-3.3-70b-versatile"
              class="w-full bg-slate-950/80 border border-slate-800 rounded-xl px-3 py-2 text-xs text-slate-100 placeholder-slate-600 focus:outline-none focus:border-cyan-500"
            />
          </div>

          <!-- Custom Base URL -->
          <div class="col-span-2">
            <label class="block text-xs text-slate-400 mb-1">Base Endpoint URL (base_url)</label>
            <input
              type="text"
              bind:value={baseURL}
              placeholder="e.g. http://localhost:1234/v1 or https://api.groq.com/openai/v1"
              class="w-full bg-slate-950/80 border border-slate-800 rounded-xl px-3 py-2 text-xs text-cyan-300 placeholder-slate-600 focus:outline-none focus:border-cyan-500 font-mono"
            />
          </div>

          <!-- Temperature -->
          <div>
            <label class="block text-xs text-slate-400 mb-1">Temperature ({temperature})</label>
            <input
              type="range"
              min="0"
              max="1"
              step="0.05"
              bind:value={temperature}
              class="w-full accent-cyan-400"
            />
          </div>

          <!-- Max Tokens -->
          <div>
            <label class="block text-xs text-slate-400 mb-1">Max Tokens</label>
            <input
              type="number"
              bind:value={maxTokens}
              class="w-full bg-slate-950/80 border border-slate-800 rounded-xl px-3 py-2 text-xs text-slate-100 focus:outline-none focus:border-cyan-500"
            />
          </div>

          <!-- Custom Headers -->
          <div class="col-span-2">
            <label class="block text-xs text-slate-400 mb-1">Custom HTTP Headers (Key: Value per line)</label>
            <textarea
              bind:value={customHeadersText}
              rows="2"
              placeholder="HTTP-Referer: https://my-app.com&#10;X-Title: HARVIS"
              class="w-full bg-slate-950/80 border border-slate-800 rounded-xl px-3 py-2 text-xs text-slate-100 font-mono placeholder-slate-600 focus:outline-none focus:border-cyan-500"
            ></textarea>
          </div>

          <!-- System Prompt Override -->
          <div class="col-span-2">
            <label class="block text-xs text-slate-400 mb-1">System Prompt Override (Leave empty for default)</label>
            <textarea
              bind:value={systemPrompt}
              rows="3"
              placeholder="You are HARVIS, an AI desktop assistant..."
              class="w-full bg-slate-950/80 border border-slate-800 rounded-xl px-3 py-2 text-xs text-slate-100 placeholder-slate-600 focus:outline-none focus:border-cyan-500"
            ></textarea>
          </div>
        </div>

        <!-- Holographic Terminal Test Output -->
        {#if isTestingLLM || testResult}
          <div class="rounded-xl bg-slate-950/90 border border-cyan-500/40 p-3 text-xs font-mono">
            <div class="flex items-center justify-between text-slate-400 mb-1">
              <span>🖥️ Connection Test Terminal Output</span>
              {#if testResult?.latency_ms}
                <span class="text-emerald-400 font-bold">{testResult.latency_ms} ms</span>
              {/if}
            </div>
            {#if isTestingLLM}
              <div class="text-amber-400 animate-pulse">⏳ Testing LLM endpoint connection...</div>
            {:else if testResult?.success}
              <div class="text-emerald-400 font-semibold mb-1">✅ {testResult.message}</div>
              <div class="text-slate-300 bg-slate-900 p-2 rounded border border-slate-800 text-[11px] whitespace-pre-wrap">{testResult.response}</div>
            {:else if testResult}
              <div class="text-red-400 font-semibold">❌ {testResult.message}</div>
            {/if}
          </div>
        {/if}

      {:else if activeTab === 'system'}
        <!-- System Perception & Voice Config -->
        <div class="space-y-4 text-xs">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-slate-400 mb-1">Display Server</label>
              <select
                bind:value={displayServer}
                class="w-full bg-slate-950/80 border border-slate-800 rounded-xl px-3 py-2 text-slate-100 focus:outline-none focus:border-cyan-500"
              >
                <option value="x11">X11 (xdotool + maim)</option>
                <option value="wayland">Wayland (grim)</option>
              </select>
            </div>

            <div>
              <label class="block text-slate-400 mb-1">Wake Word</label>
              <input
                type="text"
                bind:value={wakeWord}
                class="w-full bg-slate-950/80 border border-slate-800 rounded-xl px-3 py-2 text-slate-100 focus:outline-none focus:border-cyan-500"
              />
            </div>

            <div>
              <label class="block text-slate-400 mb-1">TTS Voice Engine</label>
              <select
                bind:value={ttsEngine}
                class="w-full bg-slate-950/80 border border-slate-800 rounded-xl px-3 py-2 text-slate-100 focus:outline-none focus:border-cyan-500"
              >
                <option value="espeak-ng">espeak-ng (Offline, Lightweight)</option>
                <option value="piper">piper-tts (Natural Neural Voice)</option>
              </select>
            </div>

            <div>
              <label class="block text-slate-400 mb-1">AT-SPI2 Depth Limit ({atspiDepthLimit})</label>
              <input
                type="range"
                min="2"
                max="10"
                bind:value={atspiDepthLimit}
                class="w-full accent-cyan-400"
              />
            </div>
          </div>
        </div>
      {/if}
    </div>

    <!-- Action Footer -->
    <div class="flex items-center justify-between px-6 py-4 border-t border-slate-800 bg-slate-950/50">
      <div class="flex items-center space-x-2">
        <button
          type="button"
          on:click={handleTestConnection}
          disabled={isTestingLLM}
          class="px-4 py-2 rounded-xl bg-amber-500/20 hover:bg-amber-500/30 border border-amber-500/50 text-amber-300 text-xs font-bold transition-all flex items-center gap-1.5 disabled:opacity-50"
        >
          <span>🧪</span> Test Connection
        </button>

        {#if saveResult}
          <span class="text-xs font-semibold {saveResult.success ? 'text-emerald-400' : 'text-red-400'}">
            {saveResult.message}
          </span>
        {/if}
      </div>

      <button
        type="button"
        on:click={handleSaveConfig}
        class="px-5 py-2 rounded-xl bg-gradient-to-r from-cyan-500 to-teal-400 hover:from-cyan-400 hover:to-teal-300 text-slate-950 font-bold text-xs shadow-lg shadow-cyan-500/30 transition-all transform hover:scale-105"
      >
        💾 Save & Apply Live
      </button>
    </div>

  </div>
</div>
