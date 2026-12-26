'use client'

import type * as React from 'react'

import type { EmojiCategoryList } from '@platejs/emoji'
import {
  BasketballIcon,
  ClockIcon,
  CompassIcon,
  FlagIcon,
  HamburgerIcon,
  LeafIcon,
  LightbulbIcon,
  MagnifyingGlassIcon,
  MusicNoteIcon,
  SmileyIcon,
  StarIcon,
  XIcon,
  type Icon,
} from '@phosphor-icons/react'

function categoryIcon(CategoryIcon: Icon) {
  const icon = <CategoryIcon className="size-full" />

  return { outline: icon, solid: icon }
}

export const emojiCategoryIcons: Record<
  EmojiCategoryList,
  { outline: React.ReactElement; solid: React.ReactElement }
> = {
  activity: categoryIcon(BasketballIcon),
  custom: categoryIcon(StarIcon),
  flags: categoryIcon(FlagIcon),
  foods: categoryIcon(HamburgerIcon),
  frequent: categoryIcon(ClockIcon),
  nature: categoryIcon(LeafIcon),
  objects: categoryIcon(LightbulbIcon),
  people: categoryIcon(SmileyIcon),
  places: categoryIcon(CompassIcon),
  symbols: categoryIcon(MusicNoteIcon),
}

export const emojiSearchIcons = {
  delete: <XIcon className="size-4 text-current" />,
  loupe: <MagnifyingGlassIcon className="size-4 text-current" />,
}
