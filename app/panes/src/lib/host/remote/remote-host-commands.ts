import type { PairRemoteHostRequest } from '@/lib/host/remote/pair-remote-host-request'
import { tauriInvoke } from '@/lib/native/tauri-runtime'

export async function registerRemoteHost(hostId: string, endpoint: string): Promise<void> {
  await tauriInvoke('register_remote_host', { hostId, endpoint })
}

export async function unregisterRemoteHost(hostId: string): Promise<void> {
  await tauriInvoke('unregister_remote_host', { hostId })
}

export async function forgetHostToken(hostId: string): Promise<void> {
  await tauriInvoke('forget_host_token', { hostId })
}

export async function probeRemoteFingerprint(endpoint: string): Promise<string> {
  return tauriInvoke<string>('probe_remote_fingerprint', { endpoint })
}

export async function greetRemoteHost(endpoint: string, fingerprint: string): Promise<void> {
  await tauriInvoke('greet_remote_host', { endpoint, fingerprint })
}

export async function pairRemoteHost(request: PairRemoteHostRequest): Promise<string> {
  return tauriInvoke<string>('pair_remote_host', { ...request })
}
