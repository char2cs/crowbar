import { describe, expect, it } from 'vitest'
import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'
import { markerPill } from '@/features/agent/transcript/rows/notice/marker-pill'

const marker = (parts: Partial<MarkerItem>): MarkerItem =>
  ({ kind: 'marker', id: 'm', seq: 1, at: '', marker: 'warning', ...parts }) as MarkerItem

describe('markerPill', () => {
  it.each([
    {
      name: 'a finished compaction',
      item: { marker: 'compaction_ended' },
      want: { label: 'Compacted', testId: 'agent-compaction-divider' },
    },
    {
      name: 'a session carried on from the record',
      item: { marker: 'from_record' },
      want: {
        label: 'Session lost · continued from Crowbar’s record',
        testId: 'agent-from-record-divider',
      },
    },
    {
      name: 'a model change',
      item: { marker: 'model_changed', detail: 'opus' },
      want: { label: 'Model: opus', testId: 'agent-model-switch-divider' },
    },
    {
      name: 'a model change to the default',
      item: { marker: 'model_changed' },
      want: { label: 'Model: default', testId: 'agent-model-switch-divider' },
    },
    {
      name: 'an effort change',
      item: { marker: 'effort_changed', detail: 'high' },
      want: { label: 'Effort: high', testId: 'agent-effort-switch-divider' },
    },
    {
      name: 'a provider switch',
      item: { marker: 'provider_switched', detail: 'acme' },
      want: { label: 'Switched to acme', testId: 'agent-provider-switch-divider' },
    },
    {
      name: 'a switch of everything at launch',
      item: {
        marker: 'provider_switched',
        parts: [
          { marker: 'provider_switched', detail: 'acme' },
          { marker: 'model_changed' },
          { marker: 'effort_changed', detail: 'low' },
        ],
      },
      want: {
        label: 'Switched to acme · default model · low effort',
        testId: 'agent-switch-divider',
      },
    },
    {
      name: 'a move to another workspace',
      item: { marker: 'move', move: { phase: 'done', label: 'Alpha' } },
      want: { label: 'Moved to Alpha', testId: 'agent-move-divider' },
    },
    {
      name: 'a marker with no wording of its own',
      item: { marker: 'stopped', detail: 'by hand' },
      want: { label: 'by hand', testId: 'agent-marker-divider' },
    },
  ])('words $name', ({ item, want }) => {
    expect(markerPill(marker(item as Partial<MarkerItem>), [])).toEqual(want)
  })

  it('names a provider by its display name', () => {
    const providers = [{ id: 'acme', displayName: 'Acme' }] as never
    const pill = markerPill(marker({ marker: 'provider_switched', detail: 'acme' }), providers)
    expect(pill.label).toBe('Switched to Acme')
  })
})
