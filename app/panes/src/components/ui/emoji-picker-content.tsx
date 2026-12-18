'use client'

import * as React from 'react'

import type { Emoji } from '@emoji-mart/data'
import { type EmojiCategoryList, type GridRow, EmojiSettings } from '@platejs/emoji'
import type { UseEmojiPickerType } from '@platejs/emoji/react'

import { cn } from '@/lib/styling/class-names'

const EMOJI_FONT_FAMILY =
  '"Apple Color Emoji", "Segoe UI Emoji", NotoColorEmoji, "Noto Color Emoji", "Segoe UI Symbol", "Android Emoji", EmojiSymbols'
const STICKY_HEADER_CLASS =
  '-top-px sticky z-1 bg-popover/90 p-1 py-2 font-semibold text-sm backdrop-blur-xs'
const SCROLL_CLASS = cn(
  'h-full min-h-[50%] overflow-y-auto overflow-x-hidden px-2',
  '[&::-webkit-scrollbar]:w-4',
  '[&::-webkit-scrollbar-button]:hidden [&::-webkit-scrollbar-button]:size-0',
  '[&::-webkit-scrollbar-thumb]:min-h-11 [&::-webkit-scrollbar-thumb]:rounded-full [&::-webkit-scrollbar-thumb]:bg-muted [&::-webkit-scrollbar-thumb]:hover:bg-muted-foreground/25',
  '[&::-webkit-scrollbar-thumb]:border-4 [&::-webkit-scrollbar-thumb]:border-popover [&::-webkit-scrollbar-thumb]:border-solid [&::-webkit-scrollbar-thumb]:bg-clip-padding',
)

type I18nProps = Pick<UseEmojiPickerType, 'i18n'>
type EmojiSettings = NonNullable<UseEmojiPickerType['settings']>
type PickerHandlers = Pick<UseEmojiPickerType, 'emojiLibrary' | 'onMouseOver' | 'onSelectEmoji'>

type EmojiButtonProps = {
  emoji: Emoji
  index: number
  onMouseOver: (emoji?: Emoji) => void
  onSelect: (emoji: Emoji) => void
}

const EmojiButton = React.memo(function EmojiButton({
  emoji,
  index,
  onMouseOver,
  onSelect,
}: EmojiButtonProps) {
  return (
    <button
      className="group relative flex size-9 cursor-pointer items-center justify-center border-none bg-transparent text-2xl leading-none"
      onClick={() => onSelect(emoji)}
      onMouseEnter={() => onMouseOver(emoji)}
      onMouseLeave={() => onMouseOver()}
      aria-label={emoji.skins[0].native}
      data-index={index}
      tabIndex={-1}
      type="button"
    >
      <div
        className="absolute inset-0 rounded-full opacity-0 group-hover:opacity-100"
        aria-hidden="true"
      />
      <span className="relative" style={{ fontFamily: EMOJI_FONT_FAMILY }} data-emoji-set="native">
        {emoji.skins[0].native}
      </span>
    </button>
  )
})

const RowOfButtons = React.memo(function RowOfButtons({
  emojiLibrary,
  row,
  onMouseOver,
  onSelectEmoji,
}: { row: GridRow } & PickerHandlers) {
  return (
    <div key={row.id} className="flex" data-index={row.id}>
      {row.elements.map((emojiId, index) => (
        <EmojiButton
          key={emojiId}
          onMouseOver={onMouseOver}
          onSelect={onSelectEmoji}
          emoji={emojiLibrary.getEmoji(emojiId)}
          index={index}
        />
      ))}
    </div>
  )
})

type CategorySectionProps = {
  categoryId: EmojiCategoryList
  isVisible: boolean
  rowWidth: number
} & PickerHandlers &
  I18nProps & { settings: EmojiSettings }

function CategorySection(props: CategorySectionProps) {
  const { categoryId, emojiLibrary, i18n, isVisible, rowWidth, settings } = props
  const section = emojiLibrary.getGrid().section(categoryId)
  const rows: GridRow[] = isVisible ? section.getRows() : []

  return (
    <div ref={section.root} style={{ width: rowWidth }} data-id={categoryId}>
      <div className={STICKY_HEADER_CLASS}>{i18n.categories[categoryId]}</div>
      <div
        className="relative flex flex-wrap"
        style={{ height: section.getRows().length * settings.buttonSize.value }}
      >
        {rows.map((row) => (
          <RowOfButtons
            key={row.id}
            onMouseOver={props.onMouseOver}
            onSelectEmoji={props.onSelectEmoji}
            emojiLibrary={emojiLibrary}
            row={row}
          />
        ))}
      </div>
    </div>
  )
}

type SearchListProps = { rowWidth: number } & PickerHandlers &
  I18nProps &
  Pick<UseEmojiPickerType, 'searchResult'>

function SearchList({
  emojiLibrary,
  i18n,
  onMouseOver,
  onSelectEmoji,
  rowWidth,
  searchResult,
}: SearchListProps) {
  return (
    <div style={{ width: rowWidth }} data-id="search">
      <div className={cn(STICKY_HEADER_CLASS, 'text-card-foreground')}>{i18n.searchResult}</div>
      <div className="relative flex flex-wrap">
        {searchResult.map((emoji: Emoji, index: number) => (
          <EmojiButton
            key={emoji.id}
            onMouseOver={onMouseOver}
            onSelect={onSelectEmoji}
            emoji={emojiLibrary.getEmoji(emoji.id)}
            index={index}
          />
        ))}
      </div>
    </div>
  )
}

type EmojiPickerContentProps = I18nProps &
  Pick<
    UseEmojiPickerType,
    | 'emojiLibrary'
    | 'isSearching'
    | 'onMouseOver'
    | 'onSelectEmoji'
    | 'refs'
    | 'searchResult'
    | 'settings'
    | 'visibleCategories'
  >

type ListProps = EmojiPickerContentProps & {
  rowWidth: number
  settings: EmojiSettings
}

function CategoryList(props: ListProps) {
  const { emojiLibrary, visibleCategories } = props
  const sections = emojiLibrary.getGrid().sections()

  return sections.map(({ id }) => (
    <CategorySection
      key={id}
      categoryId={id}
      isVisible={Boolean(visibleCategories.get(id))}
      {...props}
    />
  ))
}

export function EmojiPickerContent(props: EmojiPickerContentProps) {
  const { isSearching = false, refs, settings = EmojiSettings } = props
  const rowWidth = settings.perLine.value * settings.buttonSize.value
  const listProps = { ...props, rowWidth, settings }

  return (
    <div ref={refs.current.contentRoot} className={SCROLL_CLASS} data-id="scroll">
      <div ref={refs.current.content} className="h-full">
        {isSearching ? <SearchList {...listProps} /> : <CategoryList {...listProps} />}
      </div>
    </div>
  )
}
