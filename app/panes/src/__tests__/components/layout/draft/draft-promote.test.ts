import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { DraftPrompt } from '@/components/layout/draft/draft-prompt'
import { promoteDraftThread } from '@/components/layout/draft/draft-promote'
import * as drafts from '@/components/layout/draft/draft-thread'
import { useDraftSendingStore } from '@/features/agent/lib/chat/draft-chat'
import * as starts from '@/components/layout/draft/draft-start'
import { forgetFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import { pushedFlow } from '@/__tests__/__fixtures__/composer/flow-source'
import * as reports from '@/__tests__/__fixtures__/daemon/reports'

const prompt = { text: 'hello', provider: 'claude', model: '', effort: '' }
const promote = (sent: DraftPrompt = prompt) => promoteDraftThread('p1', sent)
const draft = {
  paneId: 'p1',
  draftId: 'd1',
  spaceId: 's1',
  folderId: 'f1',
  parentThreadId: 't1',
  mode: 'new',
} as const

beforeEach(() => {
  useDraftSendingStore.setState({}, true)
  useFooterFeed.setState({ footers: [], state: { waiting: [], didNotAnswer: [] } })
  forgetFooterValues('d1')
  vi.restoreAllMocks()
  vi.spyOn(drafts, 'draftOfPane').mockReturnValue(draft)
})

describe('promoteDraftThread', () => {
  it.each([
    ['a flow that submits sends no fields', true, []],
    ['a flow that does not sends them', false, [{ ext: 'git', submit: 'git.go', values: {} }]],
    ['a flow nobody described sends none', undefined, []],
  ])('%s', async (_, submits, footers) => {
    const flow = { ext: 'workflow', id: 'new-workflow' }
    vi.spyOn(drafts, 'draftOfPane').mockReturnValue({ ...draft, flow })
    pushedFlow(submits === undefined ? undefined : { question: 'What?', submits })
    useFooterFeed.setState({ footers: [{ extensionId: 'git', fields: [], submit: 'git.go' }] })
    const created = vi.spyOn(starts, 'startDraftThread').mockResolvedValue()
    await promote()
    expect(created.mock.calls[0]![0].footers).toEqual(footers)
  })

  it('promotes a draft once at a time and reports it sending until it settles', async () => {
    let fail = () => {}
    const created = vi
      .spyOn(starts, 'startDraftThread')
      .mockImplementationOnce(
        () => new Promise<void>((_, reject) => (fail = () => reject(new Error('refused')))),
      )
      .mockResolvedValue()
    const first = promote()
    expect(useDraftSendingStore.getState().d1).toBe(true)

    await promote()
    expect(created).toHaveBeenCalledOnce()

    fail()
    await expect(first).rejects.toThrow('refused')
    expect(useDraftSendingStore.getState().d1).toBe(false)

    await promote()
    expect(created).toHaveBeenCalledTimes(2)
  })

  it('counts a prompt as taken once its chat exists, reporting what failed after', async () => {
    const reported = reports.watchToasts()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.spyOn(drafts, 'finishDraftThread').mockRejectedValue(reports.refusal('storage is full'))
    vi.spyOn(starts, 'startDraftThread').mockImplementation(async (start) => {
      drafts.showSentThread(start.draft, 'c1', { text: '', presentation: 'chat' })
      await start.onCreated('c1')
    })

    await expect(promote()).resolves.toBe(true)

    reports.expectReported(reported, 'Could not send that prompt', 'storage is full')
    expect(useDraftSendingStore.getState().d1).toBe(false)
  })

  it.each([
    ['a plain prompt rides with the create', prompt, 'hello', ''],
    [
      'a prompt with files is sent after the upload',
      { ...prompt, files: [new File([], 'a')] },
      '',
      'hello',
    ],
    [
      'a terminal start sends no text',
      { ...prompt, presentation: 'terminal' as const },
      '',
      'hello',
    ],
  ])('%s', async (_name, sent, carried, handed) => {
    const finish = vi.spyOn(drafts, 'finishDraftThread').mockResolvedValue()
    const start = vi.spyOn(starts, 'startDraftThread').mockImplementation(async (asked) => {
      await asked.onCreated('c1')
    })

    await promote(sent)

    expect(start.mock.calls[0]?.[0]).toMatchObject({ draft, prompt: carried, providerId: 'claude' })
    expect(finish.mock.calls[0]?.[1].text).toBe(carried ? '' : handed)
  })

  it.each([
    ['accepts', (start: Parameters<typeof starts.startDraftThread>[0]) => start.onCreated('c1')],
    ['refuses', async () => {}],
  ])('says the draft is being sent until the daemon %s it', async (_name, answer) => {
    vi.spyOn(drafts, 'finishDraftThread').mockResolvedValue()
    vi.spyOn(starts, 'startDraftThread').mockImplementation(async (start) => {
      expect(useDraftSendingStore.getState().d1).toBe(true)
      await answer(start)
    })

    await promote()

    expect(useDraftSendingStore.getState().d1).toBe(false)
  })

  it('hands the chosen model, effort and level to the create', async () => {
    const start = vi.spyOn(starts, 'startDraftThread').mockResolvedValue()

    await promote({ ...prompt, model: 'opus', effort: 'high', permissionLevel: 'guarded' })

    expect(start.mock.calls[0]?.[0].choice).toEqual({
      model: 'opus',
      effort: 'high',
      permissionLevel: 'guarded',
    })
  })

  it('hands the placement of the prompt to the create', async () => {
    const start = vi.spyOn(starts, 'startDraftThread').mockResolvedValue()

    await promote({ ...prompt, placement: 'pip' })

    expect(start.mock.calls[0]?.[0].placement).toBe('pip')
  })

  it('hands the footer values of the draft to the create', async () => {
    useFooterFeed.setState({ footers: [{ extensionId: 'git', fields: [], submit: 'git.create' }] })
    const start = vi.spyOn(starts, 'startDraftThread').mockResolvedValue()

    await promote()

    expect(start.mock.calls[0]?.[0].footers).toEqual([
      { ext: 'git', submit: 'git.create', values: {} },
    ])
  })
})
