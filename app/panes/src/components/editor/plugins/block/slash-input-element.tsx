'use client'

import * as React from 'react'

import type { PlateEditor, PlateElementProps } from 'platejs/react'

import {
  CodeIcon,
  LightbulbIcon,
  ListBulletsIcon,
  ListNumbersIcon,
  ParagraphIcon,
  QuotesIcon,
  RadicalIcon,
  SquareIcon,
  TableIcon,
  TextHOneIcon,
  TextHThreeIcon,
  TextHTwoIcon,
} from '@phosphor-icons/react'
import { type TComboboxInputElement, KEYS } from 'platejs'
import { PlateElement } from 'platejs/react'

import { insertBlock, insertInlineElement } from '@/components/ui/block/transforms'

import { InlineCombobox } from '@/components/ui/inline-combobox/inline-combobox'
import { InlineComboboxContent } from '@/components/ui/inline-combobox/inline-combobox-content'
import { InlineComboboxEmpty } from '@/components/ui/inline-combobox/inline-combobox-empty'
import { InlineComboboxGroup } from '@/components/ui/inline-combobox/group/inline-combobox-group'
import { InlineComboboxGroupLabel } from '@/components/ui/inline-combobox/group/inline-combobox-group-label'
import { InlineComboboxInput } from '@/components/ui/inline-combobox/inline-combobox-input'
import { InlineComboboxItem } from '@/components/ui/inline-combobox/inline-combobox-item'

type SlashItemType = {
  icon: React.ReactNode
  value: string
  onSelect: (editor: PlateEditor, value: string) => void
  focusEditor?: boolean
  keywords?: string[]
  label?: string
}

type Group = {
  group: string
  items: SlashItemType[]
}

const insertBlockItem = (editor: PlateEditor, value: string) =>
  insertBlock(editor, value, { upsert: true })

const insertInlineItem = (editor: PlateEditor, value: string) => insertInlineElement(editor, value)

type RawItem = Omit<SlashItemType, 'onSelect'>

const BLOCK_ITEMS: RawItem[] = [
  {
    icon: <ParagraphIcon />,
    keywords: ['paragraph'],
    label: 'Text',
    value: KEYS.p,
  },
  {
    icon: <TextHOneIcon />,
    keywords: ['title', 'h1'],
    label: 'Heading 1',
    value: KEYS.h1,
  },
  {
    icon: <TextHTwoIcon />,
    keywords: ['subtitle', 'h2'],
    label: 'Heading 2',
    value: KEYS.h2,
  },
  {
    icon: <TextHThreeIcon />,
    keywords: ['subtitle', 'h3'],
    label: 'Heading 3',
    value: KEYS.h3,
  },
  {
    icon: <ListBulletsIcon />,
    keywords: ['unordered', 'ul', '-'],
    label: 'Bulleted list',
    value: KEYS.ul,
  },
  {
    icon: <ListNumbersIcon />,
    keywords: ['ordered', 'ol', '1'],
    label: 'Numbered list',
    value: KEYS.ol,
  },
  {
    icon: <SquareIcon />,
    keywords: ['checklist', 'task', 'checkbox', '[]'],
    label: 'To-do list',
    value: KEYS.listTodo,
  },
  {
    icon: <CodeIcon />,
    keywords: ['```'],
    label: 'Code Block',
    value: KEYS.codeBlock,
  },
  {
    icon: <TableIcon />,
    label: 'Table',
    value: KEYS.table,
  },
  {
    icon: <QuotesIcon />,
    keywords: ['citation', 'blockquote', 'quote', '>'],
    label: 'Blockquote',
    value: KEYS.blockquote,
  },
  {
    icon: <LightbulbIcon />,
    keywords: ['note'],
    label: 'Callout',
    value: KEYS.callout,
  },
  {
    icon: <RadicalIcon />,
    label: 'Equation',
    value: KEYS.equation,
  },
]

const INLINE_ITEMS: RawItem[] = [
  {
    focusEditor: false,
    icon: <RadicalIcon />,
    label: 'Inline Equation',
    value: KEYS.inlineEquation,
  },
]

const groups: Group[] = [
  {
    group: 'Basic blocks',
    items: BLOCK_ITEMS.map((item) => ({ ...item, onSelect: insertBlockItem })),
  },
  { group: 'Inline', items: INLINE_ITEMS.map((item) => ({ ...item, onSelect: insertInlineItem })) },
]

type SlashItem = SlashItemType

function SlashItemRow({
  editor,
  group,
  item,
}: {
  editor: PlateEditor
  group: string
  item: SlashItem
}) {
  const { focusEditor, icon, keywords, label, value, onSelect } = item

  return (
    <InlineComboboxItem
      value={value}
      onClick={() => onSelect(editor, value)}
      label={label}
      focusEditor={focusEditor}
      group={group}
      keywords={keywords}
    >
      <div className="mr-2 text-muted-foreground">{icon}</div>
      {label ?? value}
    </InlineComboboxItem>
  )
}

function SlashGroup({ editor, group, items }: Group & { editor: PlateEditor }) {
  return (
    <InlineComboboxGroup>
      <InlineComboboxGroupLabel>{group}</InlineComboboxGroupLabel>

      {items.map((item) => (
        <SlashItemRow key={item.value} editor={editor} group={group} item={item} />
      ))}
    </InlineComboboxGroup>
  )
}

export function SlashInputElement(props: PlateElementProps<TComboboxInputElement>) {
  const { editor, element } = props

  return (
    <PlateElement {...props} as="span">
      <InlineCombobox element={element} trigger="/">
        <InlineComboboxInput />

        <InlineComboboxContent>
          <InlineComboboxEmpty>No results</InlineComboboxEmpty>

          {groups.map((entry) => (
            <SlashGroup key={entry.group} editor={editor} {...entry} />
          ))}
        </InlineComboboxContent>
      </InlineCombobox>

      {props.children}
    </PlateElement>
  )
}
