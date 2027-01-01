import UIKit

final class DotSpinner: UIView {
  private static let motion = "dots"
  private static let half: CGFloat = 0.5

  private let strip: DotStrip?
  private let dots: [CALayer]

  var isTurning: Bool { dots.contains { $0.animation(forKey: Self.motion) != nil } }

  init(_ strip: DotStrip?) {
    self.strip = strip
    dots = strip?.dots.map { _ in CALayer() } ?? []
    super.init(frame: .zero)
    dots.forEach(layer.addSublayer)
    color()
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    guard let strip else { return }
    let scale = bounds.width / strip.side
    for (layer, dot) in zip(dots, strip.dots) {
      layer.frame = dot.frame.applying(CGAffineTransform(scaleX: scale, y: scale))
      layer.cornerRadius = layer.bounds.width * Self.half
    }
  }

  override func tintColorDidChange() {
    super.tintColorDidChange()
    color()
  }

  func turn() {
    guard let strip, !isTurning else { return }
    let still = strip.stillFrame
    for (layer, dot) in zip(dots, strip.dots) {
      layer.opacity = Float(dot.shares[still])
      guard !UIAccessibility.isReduceMotionEnabled else { continue }
      layer.add(motion(dot.shares, over: strip.duration), forKey: Self.motion)
    }
  }

  func rest() {
    for layer in dots { layer.removeAnimation(forKey: Self.motion) }
  }

  private func motion(
    _ shares: [Double],
    over duration: Double
  ) -> CAKeyframeAnimation {
    let motion = CAKeyframeAnimation(keyPath: "opacity")
    motion.values = shares
    motion.calculationMode = .discrete
    motion.duration = duration
    motion.repeatCount = .infinity
    motion.isRemovedOnCompletion = false
    return motion
  }

  private func color() {
    for layer in dots { layer.backgroundColor = tintColor.cgColor }
  }
}
