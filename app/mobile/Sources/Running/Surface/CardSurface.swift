import UIKit

final class CardSurface: UIView {
  private static let thinnest: CGFloat = 0.92
  private static let rim: CGFloat = 1

  let shadow = UIImageView(image: CardShadow.picture())
  let glass = UIVisualEffectView(effect: UIGlassEffect())
  let bed = UIView()
  let ground = CardGround(frame: .zero)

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
    bed.cornerConfiguration = .capsule(maximumRadius: CardShape.corner - Self.rim)
    bed.clipsToBounds = true
    bed.isUserInteractionEnabled = false
    bed.addSubview(ground)
    glass.contentView.addSubview(bed)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    shadow.frame = bounds.insetBy(dx: -CardShadow.reach, dy: -CardShadow.reach)
    glass.frame = bounds
    let room = CGRect(
      x: Self.rim,
      y: Self.rim,
      width: max(0, bounds.width - Self.rim - Self.rim),
      height: max(0, bounds.height - Self.rim - Self.rim)
    )
    bed.frame = room
    bed.bounds.origin = room.origin
  }

  func fill(_ progress: CGFloat) {
    let raised = min(max(progress, 0), 1)
    ground.alpha = Self.thinnest + (1 - Self.thinnest) * raised
  }
}
