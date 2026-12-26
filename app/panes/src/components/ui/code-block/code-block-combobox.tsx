'use client'

import * as React from 'react'

import { Command as CommandPrimitive } from 'cmdk'
import { CheckIcon, MagnifyingGlassIcon } from '@phosphor-icons/react'
import type { TCodeBlockElement } from 'platejs'
import { useEditorRef, useElement, useReadOnly } from 'platejs/react'
import { Popover as PopoverPrimitive } from '@base-ui/react/popover'

import { Button } from '@/components/ui/button/button'
import { cn } from '@/lib/styling/class-names'

import { CodeBlockLanguageLabel } from './code-block-language-label'
import { codeBlockLanguages, getCodeBlockLanguageLabel } from './code-block-languages'

const POPOVER_SIDE_OFFSET = 4
const PLAIN_TEXT = 'plaintext'

function PopoverContent({
  children,
  className,
}: {
  children: React.ReactNode
  className?: string
}) {
  return (
    <PopoverPrimitive.Portal>
      <PopoverPrimitive.Positioner className="z-50" sideOffset={POPOVER_SIDE_OFFSET}>
        <PopoverPrimitive.Popup
          className={cn(
            'rounded-md border bg-popover text-popover-foreground shadow-md outline-hidden',
            className,
          )}
        >
          {children}
        </PopoverPrimitive.Popup>
      </PopoverPrimitive.Positioner>
    </PopoverPrimitive.Portal>
  )
}

function Command({ className, ...props }: React.ComponentProps<typeof CommandPrimitive>) {
  return (
    <CommandPrimitive
      className={cn(
        'flex size-full flex-col overflow-hidden rounded-md bg-popover text-popover-foreground',
        className,
      )}
      {...props}
    />
  )
}

function CommandInput({
  className,
  ...props
}: React.ComponentProps<typeof CommandPrimitive.Input>) {
  return (
    <div className="flex items-center gap-2 border-b px-3" data-slot="command-input-wrapper">
      <MagnifyingGlassIcon className="size-4 shrink-0 opacity-50" />
      <CommandPrimitive.Input
        className={cn(
          'flex w-full rounded-md bg-transparent py-3 text-sm outline-hidden placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50',
          className,
        )}
        {...props}
      />
    </div>
  )
}

function CommandItem({ className, ...props }: React.ComponentProps<typeof CommandPrimitive.Item>) {
  return (
    <CommandPrimitive.Item
      className={cn(
        "relative flex cursor-default items-center gap-2 rounded-sm px-2 py-1.5 text-sm outline-hidden select-none data-[disabled=true]:pointer-events-none data-[disabled=true]:opacity-50 data-[selected=true]:bg-accent data-[selected=true]:text-accent-foreground [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
        className,
      )}
      {...props}
    />
  )
}

function filterLanguages(searchValue: string) {
  const needle = searchValue.toLowerCase()

  return codeBlockLanguages.filter(
    (language) => !searchValue || language.label.toLowerCase().includes(needle),
  )
}

type LanguageListProps = {
  items: typeof codeBlockLanguages
  selected: string
  onSelect: Dispatch<string>
}

type Dispatch<T> = React.Dispatch<T>

function LanguageList({ items, onSelect, selected }: LanguageListProps) {
  return (
    <CommandPrimitive.List className="h-[344px] overflow-x-hidden overflow-y-auto">
      <CommandPrimitive.Group className="overflow-hidden p-1 text-foreground [&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5 [&_[cmdk-group-heading]]:text-xs [&_[cmdk-group-heading]]:font-medium [&_[cmdk-group-heading]]:text-muted-foreground">
        {items.map((language) => (
          <CommandItem
            key={language.label}
            className="cursor-pointer"
            value={language.value}
            onSelect={onSelect}
          >
            <CheckIcon className={cn(selected === language.value ? 'opacity-100' : 'opacity-0')} />
            {language.label}
          </CommandItem>
        ))}
      </CommandPrimitive.Group>
    </CommandPrimitive.List>
  )
}

type LanguageTriggerProps = React.ComponentProps<typeof Button> & {
  label: string | null
  open: boolean
}

function LanguageTrigger({ label, open, ...props }: LanguageTriggerProps) {
  return (
    <Button
      {...props}
      size="sm"
      variant="ghost"
      className="h-6 select-none justify-between gap-1 px-2 text-muted-foreground text-xs"
      aria-expanded={open}
      role="combobox"
    >
      {label ?? 'Plain Text'}
    </Button>
  )
}

function LanguagePicker(props: LanguagePickerProps) {
  const { items, onSelect, searchValue, selected, setSearchValue } = props

  return (
    <PopoverContent className="w-[200px] p-0">
      <Command shouldFilter={false}>
        <CommandInput
          className="h-9"
          value={searchValue}
          onValueChange={setSearchValue}
          placeholder="Search language..."
        />
        <CommandPrimitive.Empty className="py-6 text-center text-sm">
          No language found.
        </CommandPrimitive.Empty>
        <LanguageList items={items} selected={selected} onSelect={onSelect} />
      </Command>
    </PopoverContent>
  )
}

type LanguagePickerProps = LanguageListProps & {
  searchValue: string
  setSearchValue: Dispatch<string>
}

function useLanguageSearch() {
  const [searchValue, setSearchValue] = React.useState('')
  const items = React.useMemo(() => filterLanguages(searchValue), [searchValue])
  const resetSearchOnClose = (isOpen: Parameters<typeof PopoverPrimitive.Root>[0]['open']) =>
    isOpen || setSearchValue('')

  return { items, resetSearchOnClose, searchValue, setSearchValue }
}

export function CodeBlockCombobox({ showLanguageLabel }: { showLanguageLabel: boolean }) {
  const [open, setOpen] = React.useState(false)
  const readOnly = useReadOnly()
  const editor = useEditorRef()
  const element = useElement<TCodeBlockElement>()
  const value = element.lang || PLAIN_TEXT
  const { items, resetSearchOnClose, searchValue, setSearchValue } = useLanguageSearch()

  const selectLanguage = (lang: string) => {
    editor.tf.setNodes<TCodeBlockElement>({ lang }, { at: element })
    setSearchValue(lang)
    setOpen(false)
  }

  if (readOnly) return showLanguageLabel ? <CodeBlockLanguageLabel lang={element.lang} /> : null

  return (
    <PopoverPrimitive.Root
      open={open}
      onOpenChange={setOpen}
      onOpenChangeComplete={resetSearchOnClose}
    >
      <PopoverPrimitive.Trigger
        render={<LanguageTrigger label={getCodeBlockLanguageLabel(value)} open={open} />}
      />
      <LanguagePicker
        items={items}
        selected={value}
        onSelect={selectLanguage}
        searchValue={searchValue}
        setSearchValue={setSearchValue}
      />
    </PopoverPrimitive.Root>
  )
}
