const DISSOLVE_LAYERS = [0, 1, 2, 3, 4, 5, 6]

export function DockDissolve() {
  return (
    <div className="dissolve" aria-hidden="true">
      {DISSOLVE_LAYERS.map((layer) => (
        <div key={layer} className="dissolve-layer" />
      ))}
    </div>
  )
}
