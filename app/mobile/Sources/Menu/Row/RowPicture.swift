import UIKit

struct RowPicture {
  private static let whole: CGFloat = 1

  let row: HeldRow
  let image: UIImage

  @MainActor
  init?(
    of row: HeldRow,
    in host: UIView
  ) {
    let frame = row.frame.rect
    guard host.window != nil, !frame.isEmpty else { return nil }
    var isDrawn = false
    let image = UIGraphicsImageRenderer(size: frame.size)
      .image { _ in
        let screen = CGRect(
          origin: CGPoint(x: -frame.minX, y: -frame.minY),
          size: host.bounds.size
        )
        isDrawn = host.drawHierarchy(in: screen, afterScreenUpdates: false)
      }
    guard isDrawn else { return nil }
    self.row = row
    self.image = image
  }

  @MainActor
  func preview(
    in host: UIView,
    onto frame: CGRect? = nil
  ) -> UITargetedDragPreview {
    let size = row.frame.rect.size
    let place = frame ?? row.frame.rect
    let parameters = UIDragPreviewParameters()
    parameters.backgroundColor = .clear
    parameters.visiblePath = UIBezierPath(
      roundedRect: CGRect(origin: .zero, size: size),
      cornerRadius: row.corner
    )
    let share = min(Self.whole, max(place.width / size.width, place.height / size.height))
    return UITargetedDragPreview(
      view: UIImageView(image: image),
      parameters: parameters,
      target: UIDragPreviewTarget(
        container: host,
        center: CGPoint(x: place.midX, y: place.midY),
        transform: CGAffineTransform(scaleX: share, y: share)
      )
    )
  }
}
