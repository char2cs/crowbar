import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  closeRowDialog,
  runExtensionRowAction,
} from '@/features/window/row-commands/extension-row-command'
import { rowActions } from '@/features/window/space-rows/extension-row-actions'
import { entityStore } from '@/core/entities/entity/entity-store'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import { ApiError } from '@/lib/errors/problem/api-error'
import { git, pushed } from '@/__tests__/__fixtures__/entities/git-extension'
import { folderRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'

const fetched = vi.hoisted(() => ({ apiFetch: vi.fn() }))
const reported = vi.hoisted(() => ({ report: vi.fn() }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: fetched.apiFetch }))
vi.mock('@/lib/host/host-resolve', () => ({ hostIdForProject: () => 'local' }))
vi.mock('@/lib/errors/report', () => ({ report: reported.report }))

const [detach, retry, discard, lock] = ['git.detach', 'git.retry', 'git.discard', 'git.lock'].map(
  (id) =>
    rowActions([git], {
      label: 'feature',
      owner: 'git',
      plainThread: false,
      retryable: false,
      decorations: pushed([{ id }]),
    })[0]!,
)

const space = { id: 's1', hostId: 'local' }
const row = { label: 'feature', space, rowId: 't1', folderId: 'f1' }

const sent = () => {
  const [path, init] = fetched.apiFetch.mock.calls[0] as [string, RequestInit]
  const headers = init.headers as Record<string, string>
  return { path, headers, body: init.body ? (JSON.parse(init.body as string) as unknown) : null }
}

const removals = () => Object.values(useLocalOperationsStore.getState().ops)

beforeEach(() => {
  fetched.apiFetch.mockReset().mockResolvedValue({})
  reported.report.mockReset()
  useLocalOperationsStore.setState({ ops: {} })
  resetEntities()
})

describe('runExtensionRowAction', () => {
  it('posts a plain action as the user’s own on the row’s Space, folder and thread', async () => {
    await runExtensionRowAction(lock!, { ...row, threadId: 't1' })

    expect(sent()).toMatchObject({
      path: '/v1/ext/git/action',
      body: { id: 'git.lock', origin: 'user', spaceId: 's1', folderId: 'f1', threadId: 't1' },
    })
    expect(sent().body).not.toHaveProperty('consent')
    expect(sent().headers).not.toHaveProperty('Idempotency-Key')
    expect(removals()).toEqual([])
  })

  it('posts a held action under a new operation that keeps work at risk, and hides the row', () => {
    void runExtensionRowAction(discard!, row)

    expect(sent().body).toEqual({
      id: 'git.discard',
      origin: 'user',
      spaceId: 's1',
      folderId: 'f1',
      consent: 'keep-work-at-risk',
      resumeConsent: 'keep-work-at-risk',
    })
    expect(sent().headers['Idempotency-Key']).toBeTruthy()
    expect(removals()).toEqual([
      expect.objectContaining({ kind: 'row.hold', folderId: 'f1', threadId: 't1' }),
    ])
  })

  it.each([
    ['a held action', discard!, 'Couldn’t Discard feature'],
    ['a plain action', detach!, 'Couldn’t Detach feature'],
  ])('brings the row back and toasts when %s is refused', async (_, action, title) => {
    const refusal = new Error('2 commits are only here')
    fetched.apiFetch.mockRejectedValue(refusal)

    await runExtensionRowAction(action, row)

    expect(removals()).toEqual([])
    expect(reported.report).toHaveBeenCalledWith(refusal, { action: title })
  })

  const atRisk = 'work-at-risk 2 uncommitted files'
  const refused = (message: string) => new ApiError(message, 403, 'forbidden')

  it('opens the dialog instead of a toast when a discard is refused over work at risk', async () => {
    fetched.apiFetch.mockRejectedValue(refused(atRisk))
    const reopen = vi.fn(() => true)

    await runExtensionRowAction(discard!, { ...row, reopen })

    expect(reopen).toHaveBeenCalledOnce()
    expect(reported.report).not.toHaveBeenCalled()
    expect(removals()).toEqual([])
  })

  it.each([
    ['another reason', discard!, 'the folder is busy'],
    ['a reason that only mentions it', discard!, `refused of git: ${atRisk}`],
    ['an action that declares no dialog for it', detach!, atRisk],
  ])('toasts a refusal for %s', async (_, action, message) => {
    fetched.apiFetch.mockRejectedValue(refused(message))
    const reopen = vi.fn(() => true)

    await runExtensionRowAction(action, { ...row, reopen })

    expect(reopen).not.toHaveBeenCalled()
    expect(reported.report).toHaveBeenCalledOnce()
  })

  it('posts the folder’s retry for a retry action and shows the folder busy at once', async () => {
    const failed = { kind: 'failed' as const, reason: 'no disk', operation: 'op' }
    putEntities('folder', [folderRecord({ id: 'f1', state: failed })])
    const state = () => entityStore.getState().byKind.folder.f1!.data.state
    fetched.apiFetch.mockRejectedValue(new Error('still no disk'))

    const running = runExtensionRowAction(retry!, row)

    expect(state()).toEqual({ kind: 'busy' })
    expect(sent().path).toBe('/v1/spaces/s1/folders/f1/retry')
    expect(sent().headers['Idempotency-Key']).toBeTruthy()
    await running
    expect(state()).toEqual(failed)
  })
})

describe('closeRowDialog', () => {
  const dialog = {
    id: 'd1',
    hostId: 'local',
    spaceId: 's1',
    extensionId: 'git',
    extensionName: 'Git',
    modal: { id: 'move-to-branch', title: 'Move', entry: 'ui/x', size: 'small' },
    params: {},
    row: { rowId: 't1' },
    onClose: 'git.move-to-branch',
    holds: false,
    failed: 'Couldn’t Move t1',
  }

  it('posts the values of a dialog that takes nothing away and leaves the row in place', () => {
    closeRowDialog(dialog, { value: { name: 'feat' } })

    expect(sent()).toMatchObject({
      path: '/v1/ext/git/action',
      body: {
        id: 'git.move-to-branch',
        origin: 'user',
        spaceId: 's1',
        threadId: 't1',
        values: { name: 'feat' },
      },
    })
    expect(sent().body).not.toHaveProperty('consent')
    expect(removals()).toEqual([])
  })

  it('hides the row of a dialog that takes it away and keeps work at risk', () => {
    closeRowDialog({ ...dialog, holds: true }, {})

    expect(sent().body).toMatchObject({ consent: 'keep-work-at-risk' })
    expect(removals()).toHaveLength(1)
  })

  it('says why when a dialog that takes nothing away is refused', async () => {
    const refusal = new Error('a turn is waiting')
    fetched.apiFetch.mockRejectedValue(refusal)

    closeRowDialog(dialog, {})

    await vi.waitFor(() =>
      expect(reported.report).toHaveBeenCalledWith(refusal, { action: dialog.failed }),
    )
  })
})
