import { describe, expect, it } from 'vitest'
import type { PaneFrame } from '@/sdk/pane-frame'
import type { ShellFrame } from '@/sdk/shell-frame'

const paneFrames: [string, PaneFrame][] = [
  ['{"kind":"modal.close"}', { kind: 'modal.close' }],
  [
    '{"kind":"modal.close","result":{"consent":"discard-work-at-risk"}}',
    { kind: 'modal.close', result: { consent: 'discard-work-at-risk' } },
  ],
  ['{"kind":"modal.setBusy","busy":true}', { kind: 'modal.setBusy', busy: true }],
  [
    '{"kind":"modal.setTitle","title":"Delete repository"}',
    { kind: 'modal.setTitle', title: 'Delete repository' },
  ],
  ['{"kind":"modal.onDismissRequest"}', { kind: 'modal.onDismissRequest' }],
  ['{"kind":"modal.dismissAnswer","close":false}', { kind: 'modal.dismissAnswer', close: false }],
  ['{"kind":"panel.context"}', { kind: 'panel.context' }],
  [
    '{"kind":"slot.action","extensionId":"git","action":"git.retry","params":{"branch":"feat/x"}}',
    {
      kind: 'slot.action',
      extensionId: 'git',
      action: 'git.retry',
      params: { branch: 'feat/x' },
    },
  ],
]

const shellFrames: [string, ShellFrame][] = [
  ['{"kind":"modal.dismissRequest"}', { kind: 'modal.dismissRequest' }],
  [
    '{"kind":"panel.context","threadId":"t1","folderId":"f1"}',
    { kind: 'panel.context', threadId: 't1', folderId: 'f1' },
  ],
  ['{"kind":"panel.contextChange"}', { kind: 'panel.contextChange' }],
  [
    '{"kind":"slot.thread-header.chips","items":[{"extensionId":"git","icon":"git-pull-request","segments":[{"text":"+4","tone":"positive","mono":true}],"action":"git.openReview"}]}',
    {
      kind: 'slot.thread-header.chips',
      items: [
        {
          extensionId: 'git',
          icon: 'git-pull-request',
          segments: [{ text: '+4', tone: 'positive', mono: true }],
          action: 'git.openReview',
        },
      ],
    },
  ],
  [
    '{"kind":"slot.thread.notices","items":[{"extensionId":"git","text":"Needs approval","tone":"warning","params":{"branch":"feat/x"}}]}',
    {
      kind: 'slot.thread.notices',
      items: [
        {
          extensionId: 'git',
          text: 'Needs approval',
          tone: 'warning',
          params: { branch: 'feat/x' },
        },
      ],
    },
  ],
  [
    '{"kind":"slot.new-thread.footer","items":[{"extensionId":"git","fields":[{"id":"mode","label":"Mode","kind":{"kind":"toggle","value":false},"required":false}],"submit":"git.create"}]}',
    {
      kind: 'slot.new-thread.footer',
      items: [
        {
          extensionId: 'git',
          fields: [
            {
              id: 'mode',
              label: 'Mode',
              kind: { kind: 'toggle', value: false },
              required: false,
            },
          ],
          submit: 'git.create',
        },
      ],
    },
  ],
]

describe('page protocol frames', () => {
  it.each(paneFrames)('a page frame keeps its wire shape: %s', (wire, frame) => {
    expect(JSON.parse(wire)).toEqual(frame)
    expect(JSON.stringify(frame)).toBe(wire)
  })

  it.each(shellFrames)('a shell frame keeps its wire shape: %s', (wire, frame) => {
    expect(JSON.parse(wire)).toEqual(frame)
    expect(JSON.stringify(frame)).toBe(wire)
  })
})
