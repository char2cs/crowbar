import UIKit

final class CardApron: UIView {
  let ground = CardGround(frame: .zero)
  let fade = CAGradientLayer()

  override init(frame: CGRect) {
    super.init(frame: frame)
    isUserInteractionEnabled = false
    ground.backgroundColor = .systemGroupedBackground
    fade.colors = [UIColor.clear.cgColor, UIColor.black.cgColor]
    layer.mask = fade
    addSubview(ground)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    ground.frame = bounds
  }

  func cover(
    from top: CGFloat,
    to middle: CGFloat
  ) {
    guard bounds.height > 0 else { return }
    CATransaction.begin()
    CATransaction.setDisableActions(true)
    fade.frame = bounds
    fade.locations = [top, middle].map { NSNumber(value: Double($0 / bounds.height)) }
    CATransaction.commit()
  }
}
