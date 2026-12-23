const SETTINGS = 'settings'

const CHANNELS = {
  sidebar: { handler: 'sidebar', receiver: '__crowbarSidebar', ready: 'sidebarReady' },
  agents: {
    handler: SETTINGS,
    receiver: '__crowbarAgentsSettings',
    ready: 'agentsSettingsReady',
  },
  extensions: {
    handler: SETTINGS,
    receiver: '__crowbarExtensionsSettings',
    ready: 'extensionsSettingsReady',
  },
  tab: { handler: SETTINGS, receiver: '__crowbarSettingsTab', ready: 'settingsTabReady' },
  files: { handler: 'files', receiver: '__crowbarFiles', ready: 'filesReady' },
} as const
type Channel = keyof typeof CHANNELS
type Handler = (typeof CHANNELS)[Channel]['handler']

type Handlers = Partial<Record<Handler, { postMessage: (message: unknown) => void }>>
interface ShellWindow {
  webkit?: { messageHandlers?: Handlers }
  [receiver: string]: unknown
}

const shell = () => window as unknown as ShellWindow

function post(channel: Channel, message: unknown): void {
  shell().webkit?.messageHandlers?.[CHANNELS[channel].handler]?.postMessage(message)
}

export function postToShell<Intent extends { type: string }>(
  channel: Channel,
  intent: Intent,
): void {
  post(channel, intent)
}

export function receiveShellSnapshots<T>(channel: Channel, onSnapshot: (snapshot: T) => void) {
  const { receiver, ready } = CHANNELS[channel]
  shell()[receiver] = onSnapshot
  post(channel, { type: ready })
  return () => {
    if (shell()[receiver] === onSnapshot) delete shell()[receiver]
  }
}
