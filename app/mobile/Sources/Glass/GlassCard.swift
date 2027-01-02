import UIKit

final class GlassCard: UIVisualEffectView {
  private static let corner: CGFloat = 22

  private(set) var isStanding = false
  private let away: CGFloat

  init(comingFrom away: CGFloat) {
    self.away = away
    super.init(effect: nil)
    cornerConfiguration = .capsule(maximumRadius: Self.corner)
    isAccessibilityElement = true
    contentView.accessibilityElementsHidden = true
    accessibilityTraits = .staticText
    isHidden = true
    isUserInteractionEnabled = false
    withdraw()
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  func stand(in frame: CGRect) {
    bounds.size = frame.size
    center = CGPoint(x: frame.midX, y: frame.midY)
    layoutIfNeeded()
  }

  func come() {
    guard !isStanding else { return }
    isStanding = true
    isHidden = false
    isUserInteractionEnabled = true
    GlassMotion.play { [self] in
      effect = UIGlassEffect()
      contentView.alpha = 1
      transform = .identity
    }
  }

  func leave(then gone: @escaping () -> Void) {
    guard isStanding else { return }
    isStanding = false
    isUserInteractionEnabled = false
    GlassMotion.play { [self] in
      withdraw()
    } after: { [self] in
      guard !isStanding else { return }
      isHidden = true
      gone()
    }
  }

  private func withdraw() {
    effect = nil
    contentView.alpha = 0
    guard !UIAccessibility.isReduceMotionEnabled else { return }
    transform = CGAffineTransform(translationX: 0, y: away)
  }
}
