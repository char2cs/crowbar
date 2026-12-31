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
    isUserInteractionEnabled = false
    card.accessibilityIdentifier = "capsule"
    words.frame = card.contentView.bounds
    card.contentView.addSubview(words)
    addSubview(card)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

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
    let width = words.width(within: most.width)
    let place = most.insetBy(dx: (most.width - width) * Self.half, dy: 0)
    card.stand(in: place.offsetBy(dx: -frame.minX, dy: -frame.minY))
  }
}
