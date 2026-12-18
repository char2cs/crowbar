export const DROP_MODE = { before: 'before', after: 'after', into: 'into' } as const

export type DropMode = (typeof DROP_MODE)[keyof typeof DROP_MODE]
