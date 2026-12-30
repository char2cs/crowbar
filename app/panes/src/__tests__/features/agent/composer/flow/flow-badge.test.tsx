import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { FlowBadge } from '@/features/agent/composer/flow/flow-badge'
import { NO_DRAFT } from '@/entries/document/draft-target'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord } from '@/__tests__/__fixtures__/entities/space-entities'

const flow = { question: 'What should happen?', submits: true }

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetEntities()
  seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
  const target = { ...NO_DRAFT, spaceId: 's1', folderId: 'f1' }
  windowPaneStore.getState().paneActions.holdDraftTarget('draft-1', target)
  putEntities('folder', [folderRecord({ id: 'f1', style: { label: 'Release' } })])
})

describe('FlowBadge', () => {
  it.each([
    ['the declared badge', { icon: 'tree-structure', label: 'New workflow' }, 'New workflow'],
    ['the row it goes under where none is declared', undefined, 'Release'],
  ])('shows %s, which can’t be pressed', (_, badge, label) => {
    render(<FlowBadge paneId="p1" flow={{ ...flow, badge }} />)
    expect(screen.getByText(label)).toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('shows nothing where there is neither', () => {
    resetEntities()
    const { container } = render(<FlowBadge paneId="p1" flow={flow} />)
    expect(container).toBeEmptyDOMElement()
  })
})
