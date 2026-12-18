'use client'

import * as React from 'react'

import { useTableBordersDropdownMenuContentState } from '@platejs/table/react'
import { useEditorRef } from 'platejs/react'

import {
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuGroup,
} from '@/components/ui/dropdown/dropdown-menu'

import {
  BorderAllIcon,
  BorderBottomIcon,
  BorderLeftIcon,
  BorderNoneIcon,
  BorderRightIcon,
  BorderTopIcon,
} from '../table-icons'

type BorderState = ReturnType<typeof useTableBordersDropdownMenuContentState>
type BorderSide = Parameters<BorderState['getOnSelectTableBorder']>[0]

type BorderOption = {
  side: BorderSide
  label: string
  Icon: React.ComponentType
  checkedKey: keyof Omit<BorderState, 'getOnSelectTableBorder'>
}

const SIDE_OPTIONS: BorderOption[] = [
  { side: 'top', label: 'Top Border', Icon: BorderTopIcon, checkedKey: 'hasTopBorder' },
  { side: 'right', label: 'Right Border', Icon: BorderRightIcon, checkedKey: 'hasRightBorder' },
  { side: 'bottom', label: 'Bottom Border', Icon: BorderBottomIcon, checkedKey: 'hasBottomBorder' },
  { side: 'left', label: 'Left Border', Icon: BorderLeftIcon, checkedKey: 'hasLeftBorder' },
]

const SUMMARY_OPTIONS: BorderOption[] = [
  { side: 'none', label: 'No Border', Icon: BorderNoneIcon, checkedKey: 'hasNoBorders' },
  { side: 'outer', label: 'Outside Borders', Icon: BorderAllIcon, checkedKey: 'hasOuterBorders' },
]

function BorderGroup({ options, state }: { options: BorderOption[]; state: BorderState }) {
  return (
    <DropdownMenuGroup>
      {options.map(({ Icon, checkedKey, label, side }) => (
        <DropdownMenuCheckboxItem
          key={side}
          checked={state[checkedKey]}
          onCheckedChange={state.getOnSelectTableBorder(side)}
        >
          <Icon />
          <div>{label}</div>
        </DropdownMenuCheckboxItem>
      ))}
    </DropdownMenuGroup>
  )
}

export function TableBordersDropdownMenuContent(
  props: React.ComponentProps<typeof DropdownMenuContent>,
) {
  const editor = useEditorRef()
  const state = useTableBordersDropdownMenuContentState()
  const focusEditor = () => {
    editor.tf.focus()

    return false
  }

  return (
    <DropdownMenuContent
      className="min-w-[220px]"
      finalFocus={focusEditor}
      align="start"
      side="right"
      sideOffset={0}
      {...props}
    >
      <BorderGroup options={SIDE_OPTIONS} state={state} />
      <BorderGroup options={SUMMARY_OPTIONS} state={state} />
    </DropdownMenuContent>
  )
}
