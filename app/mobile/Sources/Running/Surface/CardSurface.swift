import UIKit

final class CardSurface: UIView {
  private static let thinnest: CGFloat = 0.92

  let shadow = UIImageView(image: CardShadow.picture())
  let glass = UIVisualEffectView(effect: UIGlassEffect())
  let ground = UIView()

  override init(frame: CGRect) {
    super.init(frame: frame)
    glass.cornerConfiguration = .capsule(maximumRadius: CardShape.corner)
    ground.backgroundColor = .systemGroupedBackground
    ground.alpha = Self.thinnest
    accessibilityContainerType = .semanticGroup
    accessibilityLabel = "Working"
    accessibilityIdentifier = "running"
    addSubview(shadow)
    addSubview(glass)
    glass.contentView.addSubview(ground)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    shadow.frame = bounds.insetBy(dx: -CardShadow.reach, dy: -CardShadow.reach)
    glass.frame = bounds
    ground.frame = bounds
  }

  func fill(_ progress: CGFloat) {
    let raised = min(max(progress, 0), 1)
    ground.alpha = Self.thinnest + (1 - Self.thinnest) * raised
  }
}
