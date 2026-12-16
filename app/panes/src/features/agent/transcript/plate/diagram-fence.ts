export const DIAGRAM_FENCE = { mermaid: 'mermaid', excalidraw: 'excalidraw' } as const

export type DiagramFence = (typeof DIAGRAM_FENCE)[keyof typeof DIAGRAM_FENCE]

export const DIAGRAM_FENCES: readonly DiagramFence[] = Object.values(DIAGRAM_FENCE)
