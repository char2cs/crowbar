export const DIAGRAM_TARGET = { skeleton: 'skeleton', diagram: 'diagram', code: 'code' } as const

export type DiagramTarget = (typeof DIAGRAM_TARGET)[keyof typeof DIAGRAM_TARGET]
