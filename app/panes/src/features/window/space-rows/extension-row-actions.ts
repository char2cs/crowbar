import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import type { RowFacts } from '@/features/window/space-rows/row-facts'

type Declared = ExtensionContribution['actions'][number]

interface ResolvedAction {
  extensionId: string
  id: string
  label: string
  icon: string
  destructive: boolean
  enabled: boolean
  hold: boolean
  retry: boolean
  order: string
  opens: Declared['opens']
  confirm: { title: string; message: string; confirmLabel?: string } | null
}

interface ActionSubject {
  label: string
  owner: string | null
  plainThread: boolean
  retryable: boolean
  decorations: RowFacts['decorations']
}

interface State {
  id: string
  enabled?: boolean
  label?: string
  params?: [string, string][]
}

interface Pushed {
  owner: string
  state: State
}

const ELLIPSIS = /…|\.\.\./g

function isState(value: unknown): value is State {
  return typeof value === 'object' && value !== null && 'id' in value
}

function pushedStates(decorations: RowFacts['decorations']): Pushed[] {
  return decorations.flatMap(({ owner, surface, kind, data }) => {
    if (surface !== 'row.actions' || kind !== 'actions') return []
    return [data].flat().flatMap((state) => (isState(state) ? [{ owner, state }] : []))
  })
}

function doesSomething({ input, opens }: Declared): boolean {
  if (input) return false
  const actsHere = !opens || opens.newThread || opens.modal
  if (actsHere) return true
  return !opens.ideTab && !opens.sidebar
}

function pascalCase(name: string): string {
  return name
    .split('-')
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join('')
}

const filled = (text: string, params: readonly [string, string][]) =>
  params.reduce((held, [name, value]) => held.replaceAll(`{${name}}`, value), text)

function confirmOf(
  declared: Declared,
  state: State | undefined,
  label: string,
  rowLabel: string,
): ResolvedAction['confirm'] {
  const { confirm, hold, opens } = declared
  if (opens?.modal && !opens.when) return null
  if (confirm) {
    const params = state?.params ?? []
    const words = { title: filled(confirm.title, params), message: filled(confirm.body, params) }
    return confirm.confirmLabel ? { ...words, confirmLabel: confirm.confirmLabel } : words
  }
  if (!hold) return null
  return { title: `${label.replace(ELLIPSIS, '').trim()} ${rowLabel}?`, message: '' }
}

function resolved(
  extensionId: string,
  declared: Declared,
  state: State | undefined,
  rowLabel: string,
): ResolvedAction {
  const label = state?.label || declared.label
  return {
    extensionId,
    id: declared.id,
    label,
    icon: pascalCase(declared.icon),
    destructive: declared.hold || Boolean(declared.confirm?.destructive),
    enabled: state?.enabled ?? true,
    hold: declared.hold,
    retry: declared.retry,
    order: declared.order,
    opens: declared.opens,
    confirm: confirmOf(declared, state, label, rowLabel),
  }
}

type Standing = Pick<ActionSubject, 'owner' | 'plainThread'> & { extensionId: string }

function isShown(
  declared: Declared,
  state: State | undefined,
  { extensionId, owner, plainThread }: Standing,
): boolean {
  if (declared.on === 'always') return true
  if (declared.on === 'owned') return extensionId === owner
  if (declared.on === 'thread') return plainThread
  return state !== undefined
}

function actionsOf(
  extension: ExtensionContribution,
  { label, owner, plainThread, retryable }: ActionSubject,
  states: readonly Pushed[],
): ResolvedAction[] {
  const at = { extensionId: extension.id, owner, plainThread }
  const ownerSpeaks = states.some((pushed) => pushed.owner === owner)
  const retries = retryable && extension.id === owner && !ownerSpeaks
  return extension.actions.flatMap((declared) => {
    if (declared.surface !== 'row' || !doesSomething(declared)) return []
    const state = states.find(
      (pushed) => pushed.owner === extension.id && pushed.state.id === declared.id,
    )?.state
    const shown = isShown(declared, state, at) || (retries && declared.retry)
    return shown ? [resolved(extension.id, declared, state, label)] : []
  })
}

export function rowActions(
  contributions: readonly ExtensionContribution[],
  subject: ActionSubject,
): ResolvedAction[] {
  const states = pushedStates(subject.decorations)
  return contributions.flatMap((extension) => actionsOf(extension, subject, states))
}
