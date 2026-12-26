export const ROW_SHAPE =
  'flex cursor-pointer select-none items-center gap-1.5 rounded-lg border contain-layout ' +
  'px-1.5 text-[length:calc(13px*var(--app-ui-scale))] font-medium outline-none [touch-action:pan-x_pan-y] ' +
  'focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1 focus-visible:ring-offset-background'

export const ROW_BASE = `${ROW_SHAPE} h-[calc(--spacing(9)*var(--app-ui-scale,1))] mx-1.5 my-0.5`

export const ROW_INACTIVE = 'border-transparent text-foreground hover:bg-sidebar-element-idle'

export const TAB_IDLE =
  'border-transparent hover:bg-sidebar-element-hover hover:shadow-xs hover:shadow-black/10 ' +
  'hover:inset-shadow-[0_1px_var(--elevated-highlight)]'

export const ROW_HAS_VIEW_IDLE = 'bg-sidebar-element-idle'

export const ROW_NEST_TARGET = 'border-sidebar-drop-nest-edge bg-sidebar-drop-nest text-foreground'

export const ROW_INDENT_STEP = 14

export const ROW_INDENT_TRANSITION = 'motion-safe:[transition:margin-inline-start_0.1s_ease-in-out]'

export const ROW_GLYPH_BOX = 'inline-flex size-4 shrink-0 items-center justify-center'

export const ROW_SUBLABEL =
  'truncate font-mono text-[length:calc(10.5px*var(--app-ui-scale))]/[calc(13px*var(--app-ui-scale))] tabular-nums text-muted-foreground'
