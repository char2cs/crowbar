import UIKit

struct RowPicture {
  let row: HeldRow

  @MainActor
  func preview(in host: UIView) -> UITargetedPreview? {
    let frame = row.frame.rect
    let picture = host.resizableSnapshotView(
      from: frame,
      afterScreenUpdates: false,
      withCapInsets: .zero
    )
    guard let picture, host.window != nil else { return nil }
    let parameters = UIPreviewParameters()
    parameters.backgroundColor = .clear
    parameters.visiblePath = UIBezierPath(
      roundedRect: CGRect(origin: .zero, size: frame.size),
      cornerRadius: row.corner
    )
    return UITargetedPreview(
      view: picture,
      parameters: parameters,
      target: UIPreviewTarget(container: host, center: CGPoint(x: frame.midX, y: frame.midY))
    )
  }
}
