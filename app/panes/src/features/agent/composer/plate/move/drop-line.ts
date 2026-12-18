export const DROP_LINE = { top: 'top', bottom: 'bottom' } as const

export type DropLine = (typeof DROP_LINE)[keyof typeof DROP_LINE]
