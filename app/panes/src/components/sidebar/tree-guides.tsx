import '@/features/file-explorer/file-explorer/styles/file-explorer-tree.css'
import type { TreeGuideTarget } from './tree-guide-target'

const GUIDE_CAP_INSET = '4px'

interface GuideGeometry {
  baseIndent: number
  indentSize: number
  previousDepth: number
  nextDepth: number
}

interface TreeGuidesProps extends GuideGeometry {
  depth: number
  targets?: ReadonlyArray<TreeGuideTarget | null>
}

function guideStyle(level: number, geometry: GuideGeometry) {
  const { baseIndent, indentSize, previousDepth, nextDepth } = geometry
  return {
    left: `calc(${baseIndent + level * indentSize}px + var(--file-tree-guide-icon-offset, 7px))`,
    top: previousDepth <= level ? GUIDE_CAP_INSET : '0',
    bottom: nextDepth <= level ? GUIDE_CAP_INSET : '0',
  }
}

function GuideLine({
  level,
  target,
  geometry,
}: {
  level: number
  target: TreeGuideTarget | null | undefined
  geometry: GuideGeometry
}) {
  return (
    <span
      className="file-tree-guide"
      data-file-path={target?.path}
      data-is-dir={target?.isDir}
      data-path={target?.path}
      data-active={target?.isActive ? 'true' : undefined}
      style={guideStyle(level, geometry)}
    />
  )
}

export function TreeGuides({
  depth,
  baseIndent,
  indentSize,
  previousDepth,
  nextDepth,
  targets,
}: TreeGuidesProps) {
  if (depth <= 0) return null
  const geometry = { baseIndent, indentSize, previousDepth, nextDepth }
  return (
    <div className="file-tree-guides">
      {Array.from({ length: depth }, (_, level) => (
        <GuideLine key={level} level={level} target={targets?.[level]} geometry={geometry} />
      ))}
    </div>
  )
}
