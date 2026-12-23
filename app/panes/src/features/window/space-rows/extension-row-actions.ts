import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'

export type RowDecorations = NonNullable<SpaceDecorations['folder']>[string]

type Declared = ExtensionContribution['actions'][number]

export interface ResolvedAction {
  extensionId: string
  id: string
  label: string
  icon: string
  destructive: boolean
  enabled: boolean
  hold: boolean
  retry: boolean
  order: string
  confirm: { title: string; message: string } | null
}

export interface ActionSubject {
  label: string
  owner: string | null
  retryable: boolean
  decorations: RowDecorations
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

function pushedStates(decorations: RowDecorations): Pushed[] {
  return decorations
    .filter(({ surface, kind }) => surface === 'row.actions' && kind === 'actions')
    .flatMap(({ owner, data }) =>
      [data]
        .flat()
        .filter(isState)
        .map((state) => ({ owner, state })),
    )
}

function doesSomething({ input, opens }: Declared): boolean {
  if (input) return false
  if (!opens) return true
  if (opens.newThread || opens.ideTab || opens.sidebar) return false
  return !opens.modal || Boolean(opens.when)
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
  const { confirm, hold } = declared
  if (confirm) {
    const params = state?.params ?? []
    return { title: filled(confirm.title, params), message: filled(confirm.body, params) }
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
    confirm: confirmOf(declared, state, label, rowLabel),
  }
}

function isShown(declared: Declared, state: State | undefined, owns: boolean): boolean {
  if (declared.on === 'always') return true
  if (declared.on === 'owned') return owns
  return state !== undefined
}

export function rowActions(
  contributions: readonly ExtensionContribution[],
  { label, owner, retryable, decorations }: ActionSubject,
): ResolvedAction[] {
  const states = pushedStates(decorations)
  const ownerSpeaks = states.some((pushed) => pushed.owner === owner)
  return contributions.flatMap((extension) => {
    const owns = extension.id === owner
    const retries = retryable && owns && !ownerSpeaks
    return extension.actions.flatMap((declared) => {
      if (declared.surface !== 'row' || !doesSomething(declared)) return []
      const state = states.find(
        (pushed) => pushed.owner === extension.id && pushed.state.id === declared.id,
      )?.state
      const shown = isShown(declared, state, owns) || (retries && declared.retry)
      return shown ? [resolved(extension.id, declared, state, label)] : []
    })
  })
}
