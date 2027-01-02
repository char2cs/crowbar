import UIKit

final class CardSurface: UIView {
  private static let thinnest: CGFloat = 0.92
  private static let rim: CGFloat = 1
  private static let lit: CGFloat = 0.18
  private static let half: CGFloat = 0.5

  let shadow = UIImageView()
  let glass = UIVisualEffectView(effect: UIGlassEffect())
  let bed = UIView()
  let edge = UIView()
  let ground = CardGround(frame: .zero)
  var corner = CardShape.corner {
    didSet { setNeedsLayout() }
  }
  private var rounded: CGFloat?
  private var curved: CGFloat?

  override init(frame: CGRect) {
    super.init(frame: frame)
    ground.backgroundColor = .systemGroupedBackground
    ground.alpha = Self.thinnest
    accessibilityContainerType = .semanticGroup
    accessibilityLabel = "Working"
    accessibilityIdentifier = "running"
    addSubview(shadow)
    addSubview(glass)
    bed.clipsToBounds = true
    bed.isUserInteractionEnabled = false
    bed.addSubview(ground)
    glass.contentView.addSubview(bed)
    edge.layer.borderWidth = Self.rim
    edge.layer.cornerCurve = .continuous
    edge.isUserInteractionEnabled = false
    glass.contentView.addSubview(edge)
    registerForTraitChanges([UITraitUserInterfaceStyle.self]) { (view: CardSurface, _) in
      view.setNeedsLayout()
    }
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
    edge.frame = bounds
    let radius = min(corner, bounds.height * Self.half)
    cut(to: radius)
    cast(radius, CardShadow.extent(of: radius, within: bounds.height))
    let lit = traitCollection.userInterfaceStyle == .dark ? Self.lit : 0
    edge.layer.borderColor = UIColor.white.withAlphaComponent(lit).cgColor
  }

  private func cut(to radius: CGFloat) {
    guard radius != rounded else { return }
    rounded = radius
    glass.cornerConfiguration = .uniformCorners(radius: .fixed(Double(radius)))
    let within = max(0, radius - Self.rim)
    bed.cornerConfiguration = .uniformCorners(radius: .fixed(Double(within)))
    edge.layer.cornerRadius = radius
    curved = nil
  }

  private func cast(
    _ radius: CGFloat,
    _ extent: CGFloat
  ) {
    guard extent != curved else { return }
    curved = extent
    shadow.image = CardShadow.picture(corner: radius, extent: extent)
  }

  func fill(_ progress: CGFloat) {
    let raised = min(max(progress, 0), 1)
    ground.alpha = Self.thinnest + (1 - Self.thinnest) * raised
  }
}
