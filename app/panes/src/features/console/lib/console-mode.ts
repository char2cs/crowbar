export const CONSOLE_MODE = { overlay: 'overlay', push: 'push' } as const

export type ConsoleMode = (typeof CONSOLE_MODE)[keyof typeof CONSOLE_MODE]
