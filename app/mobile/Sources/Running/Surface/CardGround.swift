import UIKit

final class CardGround: UIView {
  let below = CardPaper(frame: .zero)
  let above = CardPaper(frame: .zero)
  let veil = UIView()
  private var come: CGFloat = 0

  override init(frame: CGRect) {
    super.init(frame: frame)
    isUserInteractionEnabled = false
    clipsToBounds = true
    above.alpha = 0
    for sheet in [below, above, veil] { addSubview(sheet) }
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    for sheet in [below, above, veil] { sheet.frame = bounds }
  }

  func show(_ ground: RunningGround) {
    below.show(ground.below)
    above.show(ground.above)
    settle()
  }

  func weigh(
    come share: Double,
    veil color: Tint
  ) {
    come = CGFloat(share)
    veil.backgroundColor = color.ink
    settle()
  }

  private func settle() {
    above.alpha = come
    below.weigh(fill: 1, grain: 1 - come)
    above.weigh(fill: 1, grain: 1)
  }
}
