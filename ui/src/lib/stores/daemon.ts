import { writable } from 'svelte/store';

export type DaemonState = 'IDLE' | 'LISTENING' | 'THINKING' | 'WORKING' | 'TERMINATED';

export interface ClarificationData {
  question: string;
  options: string[];
}

export interface LLMConfigData {
  provider: string;
  api_key: string;
  model: string;
  max_tokens: number;
  temperature: number;
  base_url: string;
  custom_headers: Record<string, string>;
  system_prompt: string;
  timeout_seconds: number;
}

export interface ConfigData {
  daemon: {
    port: number;
    log_level: string;
  };
  llm: LLMConfigData;
  voice: {
    enabled: boolean;
    wake_word: string;
    model_path: string;
    tts_engine: string;
    sample_rate: number;
  };
  perception: {
    display_server: string;
    screenshot_max_width: number;
    atspi_enabled: boolean;
    atspi_depth_limit: number;
    atspi_cache_duration_ms: number;
  };
}

export interface ConfigTestResultData {
  success: boolean;
  message: string;
  response?: string;
  latency_ms?: number;
}

export interface ConfigSaveResultData {
  success: boolean;
  message: string;
}

export interface DaemonStoreState {
  connected: boolean;
  state: DaemonState;
  lastAction: string;
  actionDetail: string;
  speechText: string;
  streamingToken: string;
  streamingFullText: string;
  clarification: ClarificationData | null;
  config: ConfigData | null;
  configSaveResult: ConfigSaveResultData | null;
  configTestResult: ConfigTestResultData | null;
  isTestingLLM: boolean;
  error: string | null;
}

const initialState: DaemonStoreState = {
  connected: false,
  state: 'IDLE',
  lastAction: '',
  actionDetail: '',
  speechText: '',
  streamingToken: '',
  streamingFullText: '',
  clarification: null,
  config: null,
  configSaveResult: null,
  configTestResult: null,
  isTestingLLM: false,
  error: null,
};

function createDaemonStore() {
  const { subscribe, set, update } = writable<DaemonStoreState>(initialState);
  let socket: WebSocket | null = null;
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  let retryCount = 0;

  function connect() {
    if (socket && (socket.readyState === WebSocket.CONNECTING || socket.readyState === WebSocket.OPEN)) {
      return;
    }

    try {
      socket = new WebSocket('ws://localhost:19790/ws');

      socket.onopen = () => {
        retryCount = 0;
        update(s => ({ ...s, connected: true, error: null }));
        // Request initial config on connect
        getConfig();
      };

      socket.onmessage = (event) => {
        try {
          const msg = JSON.parse(event.data);
          handleEvent(msg);
        } catch (err) {
          console.error('Failed to parse WebSocket event:', err);
        }
      };

      socket.onclose = () => {
        update(s => ({ ...s, connected: false }));
        scheduleReconnect();
      };

      socket.onerror = () => {
        update(s => ({ ...s, connected: false }));
      };
    } catch (err) {
      scheduleReconnect();
    }
  }

  function scheduleReconnect() {
    if (reconnectTimer) clearTimeout(reconnectTimer);
    const delay = Math.min(1000 * Math.pow(1.5, retryCount), 10000);
    retryCount++;
    reconnectTimer = setTimeout(connect, delay);
  }

  function handleEvent(msg: { type: string; payload: any }) {
    update(s => {
      switch (msg.type) {
        case 'STATE_CHANGE':
          return { ...s, state: msg.payload.state || 'IDLE' };

        case 'ACTION_LOG':
          return {
            ...s,
            lastAction: msg.payload.action || '',
            actionDetail: msg.payload.detail || '',
          };

        case 'SPEECH_TRANSCRIBED':
          return { ...s, speechText: msg.payload.text || '' };

        case 'LLM_STREAM':
          if (msg.payload.done) {
            return { ...s, streamingToken: '' };
          }
          return {
            ...s,
            streamingToken: msg.payload.token || '',
            streamingFullText: s.streamingFullText + (msg.payload.token || ''),
          };

        case 'CLARIFICATION':
          return {
            ...s,
            clarification: {
              question: msg.payload.question || '',
              options: msg.payload.options || [],
            },
          };

        case 'CONFIG_DATA':
          return { ...s, config: msg.payload };

        case 'CONFIG_SAVE_RESULT':
          return { ...s, configSaveResult: msg.payload };

        case 'CONFIG_TEST_RESULT':
          return { ...s, configTestResult: msg.payload, isTestingLLM: false };

        case 'ERROR':
          return { ...s, error: msg.payload.message || 'Unknown error' };

        default:
          return s;
      }
    });
  }

  function sendTextPrompt(text: string) {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({
        type: 'TEXT_PROMPT',
        payload: { text },
      }));
      update(s => ({ ...s, streamingFullText: '', speechText: text }));
    }
  }

  function sendClarificationReply(answer: string) {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({
        type: 'CLARIFICATION_REPLY',
        payload: { answer },
      }));
      update(s => ({ ...s, clarification: null }));
    }
  }

  function getConfig() {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({
        type: 'CONFIG_GET',
        payload: {},
      }));
    }
  }

  function saveConfig(configData: ConfigData) {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({
        type: 'CONFIG_SAVE',
        payload: configData,
      }));
      update(s => ({ ...s, configSaveResult: null }));
    }
  }

  function testLLM(llmConfig: LLMConfigData) {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({
        type: 'CONFIG_TEST_LLM',
        payload: llmConfig,
      }));
      update(s => ({ ...s, configTestResult: null, isTestingLLM: true }));
    }
  }

  function sendAbort() {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({
        type: 'ABORT',
        payload: {},
      }));
    }
  }

  return {
    subscribe,
    connect,
    sendTextPrompt,
    sendClarificationReply,
    getConfig,
    saveConfig,
    testLLM,
    sendAbort,
  };
}

export const daemon = createDaemonStore();
