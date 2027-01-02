import UIKit

final class CapsuleView: GlassLayer {
  private static let above: CGFloat = -22
  private static let half: CGFloat = 0.5

  let card = GlassCard(comingFrom: CapsuleView.above)
  let words: CapsuleWords
  private var shown: CapsuleRequest?

  init(
    over host: UIView,
    strip: DotStrip?
  ) {
    words = CapsuleWords(strip)
    super.init(over: host)
    autoresizingMask = []
    clipsToBounds = true
    card.accessibilityIdentifier = "capsule"
    words.frame = card.contentView.bounds
    card.contentView.addSubview(words)
    addSubview(card)
    registerForTraitChanges(GlassText.traits, action: #selector(setNeedsLayout))
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    updateTraitsIfNeeded()
    guard card.isStanding, let shown else { return }
    stand(shown)
  }

  func show(_ request: CapsuleRequest) {
    let isInPlace = card.isStanding && shown?.label != request.label
    shown = request
    guard !isInPlace else { return GlassMotion.play { [self] in stand(request) } }
    UIView.performWithoutAnimation { stand(request) }
    card.come()
  }

  func hide() {
    card.leave { [words] in words.mark.spinner.rest() }
  }

  private func stand(_ request: CapsuleRequest) {
    words.show(request)
    card.accessibilityLabel = request.label
    frame = request.clip.rect
    let most = request.frame.rect
    let size = words.size(within: most.width)
    let place = CGRect(
      x: most.midX - size.width * Self.half,
      y: most.minY,
      width: size.width,
      height: max(most.height, size.height)
    )
    card.stand(in: place.offsetBy(dx: -frame.minX, dy: -frame.minY))
  }
}
