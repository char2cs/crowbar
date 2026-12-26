'use client'

import { useEffect, useRef } from 'react'
import type * as React from 'react'

import { type EmojiCategoryList, type EmojiIconList, EmojiSettings } from '@platejs/emoji'
import type { UseEmojiPickerType } from '@platejs/emoji/react'

import { Button } from '@/components/ui/button/button'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { cn } from '@/lib/styling/class-names'

import { EmojiPickerContent } from './emoji-picker-content'
import { emojiCategoryIcons, emojiSearchIcons } from './emoji-picker-icons'

const PREVIEW_ROW_CLASS = 'flex h-14 max-h-14 min-h-14 items-center border-muted border-t p-2'
const PREVIEW_GLYPH_CLASS = 'flex items-center justify-center text-2xl'
const PREVIEW_TEXT_CLASS = 'overflow-hidden pl-2'
const CATEGORY_TOOLTIP_DELAY_MS = 500

type I18nProps = Pick<UseEmojiPickerType, 'i18n'>

type EmojiPickerProps = Omit<UseEmojiPickerType, 'icons'> & {
  icons?: EmojiIconList<React.ReactElement>
}

type SearchBarProps = {
  children: React.ReactNode
} & I18nProps &
  Pick<UseEmojiPickerType, 'searchValue' | 'setSearch'>

function EmojiPickerSearchBar({ children, i18n, searchValue, setSearch }: SearchBarProps) {
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => inputRef.current?.focus(), [])

  return (
    <div className="flex items-center px-2">
      <div className="relative flex grow items-center">
        <input
          ref={inputRef}
          className="block w-full appearance-none rounded-full border-0 bg-muted px-10 py-2 text-sm outline-none placeholder:text-muted-foreground focus-visible:outline-none"
          value={searchValue}
          onChange={(event) => setSearch(event.target.value)}
          placeholder={i18n.search}
          aria-label="Search"
          autoComplete="off"
          type="text"
        />
        {children}
      </div>
    </div>
  )
}

function EmojiPickerSearchAndClear({
  clearSearch,
  i18n,
  searchValue,
}: I18nProps & Pick<UseEmojiPickerType, 'clearSearch' | 'searchValue'>) {
  return (
    <div className="flex items-center text-foreground">
      <div className="-translate-y-1/2 absolute top-1/2 left-2.5 z-10 flex size-5 items-center justify-center text-foreground">
        {emojiSearchIcons.loupe}
      </div>
      {searchValue && (
        <Button
          size="icon"
          variant="ghost"
          className="-translate-y-1/2 absolute top-1/2 right-0.5 flex size-8 cursor-pointer items-center justify-center rounded-full border-none bg-transparent text-popover-foreground hover:bg-transparent"
          onClick={clearSearch}
          tooltip={i18n.clear}
          aria-label="Clear"
          type="button"
        >
          {emojiSearchIcons.delete}
        </Button>
      )}
    </div>
  )
}

function EmojiPreview({ emoji }: Pick<UseEmojiPickerType, 'emoji'>) {
  return (
    <div className={PREVIEW_ROW_CLASS}>
      <div className={PREVIEW_GLYPH_CLASS}>{emoji?.skins[0].native}</div>
      <div className={PREVIEW_TEXT_CLASS}>
        <div className="truncate font-semibold text-sm">{emoji?.name}</div>
        <div className="truncate text-sm">{`:${emoji?.id}:`}</div>
      </div>
    </div>
  )
}

function NoEmoji({ i18n }: I18nProps) {
  return (
    <div className={PREVIEW_ROW_CLASS}>
      <div className={PREVIEW_GLYPH_CLASS}>😢</div>
      <div className={PREVIEW_TEXT_CLASS}>
        <div className="truncate font-bold text-sm">{i18n.searchNoResultsTitle}</div>
        <div className="truncate text-sm">{i18n.searchNoResultsSubtitle}</div>
      </div>
    </div>
  )
}

function PickAnEmoji({ i18n }: I18nProps) {
  return (
    <div className={PREVIEW_ROW_CLASS}>
      <div className={PREVIEW_GLYPH_CLASS}>☝️</div>
      <div className={PREVIEW_TEXT_CLASS}>
        <div className="truncate font-semibold text-sm">{i18n.pick}</div>
      </div>
    </div>
  )
}

function EmojiPickerPreview({
  emoji,
  hasFound = true,
  i18n,
  isSearching = false,
}: I18nProps & Pick<UseEmojiPickerType, 'emoji' | 'hasFound' | 'isSearching'>) {
  const showPickEmoji = !emoji && (!isSearching || hasFound)
  const showNoEmoji = isSearching && !hasFound
  const showPreview = emoji && !showNoEmoji

  return (
    <>
      {showPreview && <EmojiPreview emoji={emoji} />}
      {showPickEmoji && <PickAnEmoji i18n={i18n} />}
      {showNoEmoji && <NoEmoji i18n={i18n} />}
    </>
  )
}

type CategoryButtonProps = {
  id: EmojiCategoryList
  isFocused: boolean
  label: string
  icon: React.ReactElement
  onClick: (id: EmojiCategoryList) => void
}

function CategoryButton({ icon, id, isFocused, label, onClick }: CategoryButtonProps) {
  const className = cn(
    'h-fit rounded-full fill-current p-1.5 text-muted-foreground hover:bg-muted hover:text-muted-foreground',
    isFocused && 'pointer-events-none bg-accent fill-current text-accent-foreground',
  )
  const button = (
    <Button
      size="sm"
      variant="ghost"
      className={className}
      onClick={() => onClick(id)}
      aria-label={label}
      type="button"
    >
      <span className="inline-flex size-5 items-center justify-center">{icon}</span>
    </Button>
  )

  return (
    <WithTooltip side="bottom" delay={CATEGORY_TOOLTIP_DELAY_MS} content={label} trigger={button} />
  )
}

type NavigationProps = {
  onClick: (id: EmojiCategoryList) => void
} & I18nProps &
  Pick<UseEmojiPickerType, 'emojiLibrary' | 'focusedCategory' | 'icons'>

function EmojiPickerNavigation({
  emojiLibrary,
  focusedCategory,
  i18n,
  icons,
  onClick,
}: NavigationProps) {
  const sections = emojiLibrary.getGrid().sections()

  return (
    <nav id="emoji-nav" className="mb-2.5 border-0 border-b border-b-border border-solid p-1.5">
      <div className="relative flex items-center justify-evenly">
        {sections.map(({ id }) => (
          <CategoryButton
            key={id}
            id={id}
            isFocused={id === focusedCategory}
            label={i18n.categories[id]}
            icon={icons.categories[id].outline}
            onClick={onClick}
          />
        ))}
      </div>
    </nav>
  )
}

const DEFAULT_ICONS = { categories: emojiCategoryIcons, search: emojiSearchIcons }

export function EmojiPicker({
  clearSearch,
  emoji,
  emojiLibrary,
  focusedCategory,
  hasFound,
  i18n,
  icons = DEFAULT_ICONS,
  isSearching,
  refs,
  searchResult,
  searchValue,
  setSearch,
  settings = EmojiSettings,
  visibleCategories,
  handleCategoryClick,
  onMouseOver,
  onSelectEmoji,
}: EmojiPickerProps) {
  return (
    <div className="flex h-[23rem] w-80 flex-col rounded-xl border bg-popover text-popover-foreground shadow-md">
      <EmojiPickerNavigation
        onClick={handleCategoryClick}
        emojiLibrary={emojiLibrary}
        focusedCategory={focusedCategory}
        i18n={i18n}
        icons={icons}
      />
      <EmojiPickerSearchBar i18n={i18n} searchValue={searchValue} setSearch={setSearch}>
        <EmojiPickerSearchAndClear
          clearSearch={clearSearch}
          i18n={i18n}
          searchValue={searchValue}
        />
      </EmojiPickerSearchBar>
      <EmojiPickerContent
        onMouseOver={onMouseOver}
        onSelectEmoji={onSelectEmoji}
        emojiLibrary={emojiLibrary}
        i18n={i18n}
        isSearching={isSearching}
        refs={refs}
        searchResult={searchResult}
        settings={settings}
        visibleCategories={visibleCategories}
      />
      <EmojiPickerPreview emoji={emoji} hasFound={hasFound} i18n={i18n} isSearching={isSearching} />
    </div>
  )
}
