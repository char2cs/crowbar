import { useEffect } from 'react'
import type { ReactNode } from 'react'
import { render } from '@testing-library/react'
import { BlockSelectionKit } from '@/components/editor/plugins/block/block-selection-kit'
import { TableKit } from '@/components/editor/plugins/insert/table-kit'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
import type { PlateEditor } from 'platejs/react'
import type { Value } from 'platejs'

export const TABLE_VALUE: Value = [
  {
    type: 'table',
    children: [
      {
        type: 'tr',
        children: [
          { type: 'th', children: [{ type: 'p', children: [{ text: 'A' }] }] },
          { type: 'th', children: [{ type: 'p', children: [{ text: 'B' }] }] },
        ],
      },
      {
        type: 'tr',
        children: [
          { type: 'td', children: [{ type: 'p', children: [{ text: 'C' }] }] },
          { type: 'td', children: [{ type: 'p', children: [{ text: 'D' }] }] },
        ],
      },
    ],
  },
]

type Harness = {
  children?: ReactNode
  readOnly?: boolean
  value?: Value
  onEditor?: (editor: PlateEditor) => void
}

function TableHarness({ children, onEditor, readOnly, value = TABLE_VALUE }: Harness) {
  const editor = usePlateEditor({ plugins: [...BlockSelectionKit, ...TableKit], value })
  useEffect(() => {
    onEditor?.(editor)
  }, [editor, onEditor])

  return (
    <TooltipProvider>
      <Plate editor={editor} readOnly={readOnly}>
        {children ?? <PlateContent />}
      </Plate>
    </TooltipProvider>
  )
}

export function renderTable(props: Harness = {}) {
  return render(<TableHarness {...props} />)
}
