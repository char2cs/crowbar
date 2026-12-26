const DISSOLVE_LAYER_COUNT = 7
const DISSOLVE_LAYERS = Array.from({ length: DISSOLVE_LAYER_COUNT }, (_, layer) => layer)

export function DockDissolve() {
  return (
    <div className="dissolve" aria-hidden="true">
      {DISSOLVE_LAYERS.map((layer) => (
        <div key={layer} className="dissolve-layer" />
      ))}
    </div>
  )
}
