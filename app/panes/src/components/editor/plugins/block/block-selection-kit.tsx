'use client'

import { BlockSelectionPlugin } from '@platejs/selection/react'
import { getPluginTypes, KEYS } from 'platejs'
import { createPlatePlugin, type PlateElementProps } from 'platejs/react'

import { BlockSelection } from '@/components/ui/block/block-selection'

const hasSelectableClass = ({
  attributes,
  className,
}: {
  attributes: { className?: string }
  className?: string
}) => [className, attributes.className].filter(Boolean).join(' ').includes('slate-selectable')

const SelectAllDocument = createPlatePlugin({ key: 'selectAllDocument' }).overrideEditor(
  ({ editor, tf: { selectAll } }) => {
    const selectAllOrDocument = () => selectAll() || (editor.tf.select([]), true)
    return { transforms: { selectAll: selectAllOrDocument } }
  },
)

const renderBelowRootNodes = (slotProps: unknown) => {
  const props = slotProps as PlateElementProps
  return hasSelectableClass(props) ? <BlockSelection {...props} /> : null
}

export const BlockSelectionKit = [
  BlockSelectionPlugin.configure(({ editor }) => ({
    options: {
      enableContextMenu: true,
      disableSelectAll: true,
      isSelectable: (element) =>
        !getPluginTypes(editor, [KEYS.column, KEYS.codeLine, KEYS.td]).includes(element.type),
    },
    render: { belowRootNodes: renderBelowRootNodes },
  })),
  SelectAllDocument,
]
