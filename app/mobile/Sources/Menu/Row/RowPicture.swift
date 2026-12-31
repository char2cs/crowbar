import UIKit

struct RowPicture {
  private static let whole: CGFloat = 1

  let row: HeldRow
  let image: UIImage?

  @MainActor
  static func render(
    _ row: HeldRow,
    in host: UIView
  ) -> UIImage? {
    let frame = row.frame.rect
    guard host.window != nil, !frame.isEmpty else { return nil }
    var isComplete = false
    let image = UIGraphicsImageRenderer(size: frame.size)
      .image { _ in
        let screen = CGRect(
          origin: CGPoint(x: -frame.minX, y: -frame.minY),
          size: host.bounds.size
        )
        isComplete = host.drawHierarchy(in: screen, afterScreenUpdates: false)
      }
    return isComplete ? image : nil
  }

  @MainActor
  func preview(in host: UIView) -> UITargetedDragPreview? {
    guard let image else { return cutOut(of: host) }
    return flight(of: image, in: host, onto: row.frame.rect)
  }

  @MainActor
  func preview(
    in host: UIView,
    onto frame: CGRect
  ) -> UITargetedDragPreview? {
    guard let image else { return nil }
    return flight(of: image, in: host, onto: frame)
  }

  @MainActor
  private func cutOut(of host: UIView) -> UITargetedDragPreview? {
    guard host.window != nil else { return nil }
    return UITargetedDragPreview(view: host, parameters: shape(row.frame.rect))
  }

  @MainActor
  private func flight(
    of image: UIImage,
    in host: UIView,
    onto place: CGRect
  ) -> UITargetedDragPreview? {
    guard host.window != nil else { return nil }
    let size = row.frame.rect.size
    let share = min(Self.whole, max(place.width / size.width, place.height / size.height))
    return UITargetedDragPreview(
      view: UIImageView(image: image),
      parameters: shape(CGRect(origin: .zero, size: size)),
      target: UIDragPreviewTarget(
        container: host,
        center: CGPoint(x: place.midX, y: place.midY),
        transform: CGAffineTransform(scaleX: share, y: share)
      )
    )
  }

  @MainActor
  private func shape(_ visible: CGRect) -> UIDragPreviewParameters {
    let parameters = UIDragPreviewParameters()
    parameters.backgroundColor = .clear
    parameters.visiblePath = UIBezierPath(roundedRect: visible, cornerRadius: row.corner)
    return parameters
  }
}
