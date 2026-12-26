import type { CSSProperties, ReactNode, RefObject } from 'react'
import type { AnchorAlign } from '@/components/ui/anchored-toast/anchor-align'
import type { AnchorSide } from '@/components/ui/anchored-toast/anchor-side'
import type { DropdownSection } from '@/components/ui/dropdown-position/dropdown-section'
import type { MenuItem } from '@/components/ui/context-menu/menu-item'

interface DropdownBaseProps {
  isOpen: boolean
  onClose: VoidFunction
  onEscape?: VoidFunction
  className?: string
  menuClassName?: string
  style?: CSSProperties
  portalContainer?: Element | DocumentFragment | null
  closeOnSelect?: boolean
  animated?: boolean
}

interface AnchorPositioning {
  anchorRef: RefObject<HTMLElement | null>
  anchorSide?: AnchorSide
  anchorAlign?: AnchorAlign
  point?: never
}

interface PointPositioning {
  point: { x: number; y: number }
  anchorRef?: never
  anchorSide?: never
  anchorAlign?: never
}

type PositioningProps = AnchorPositioning | PointPositioning

interface ItemsContent {
  items: MenuItem[]
  sections?: never
  children?: never
  searchable?: boolean
  searchPlaceholder?: string
}

interface SectionsContent {
  sections: DropdownSection[]
  items?: never
  children?: never
  searchable?: boolean
  searchPlaceholder?: string
}

interface ChildrenContent {
  children: ReactNode
  items?: never
  sections?: never
  searchable?: never
  searchPlaceholder?: never
}

type ContentProps = ItemsContent | SectionsContent | ChildrenContent

export type DropdownProps = DropdownBaseProps & PositioningProps & ContentProps
