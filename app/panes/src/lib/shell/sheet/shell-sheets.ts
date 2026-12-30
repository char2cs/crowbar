import { create } from 'zustand'
import type { ShellPart } from '@/sdk/around/shell-part'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'
import type { Wish } from '@/sdk/wish/wish'
import type { AskShell } from './ask-shell'

interface ShellSheets {
  parts: ShellPart[]
  ask: AskShell | null
}

export const useShellSheets = create<ShellSheets>()(() => ({ parts: [], ask: null }))

export function shellDraws(part: ShellPart): boolean {
  return useShellSheets.getState().parts.includes(part)
}

export function useShellDraws(part: ShellPart): boolean {
  return useShellSheets((state) => state.parts.includes(part))
}

export function askShell(wish: Wish): Promise<WishAnswer> {
  const { ask } = useShellSheets.getState()
  if (!ask) return Promise.reject(new Error(`askShell: no shell draws ${wish.kind}`))
  return new Promise((resolve) => ask(wish, resolve))
}
