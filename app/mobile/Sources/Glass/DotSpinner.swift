import UIKit

final class DotSpinner: UIView {
  private static let motion = "dots"
  private static let half: CGFloat = 0.5

  var ink = UIColor.label {
    didSet { color() }
  }

  private(set) var pattern: String?
  private var strip: DotStrip?
  private var dots: [CALayer]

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

  static func offset(
    at seconds: TimeInterval,
    over duration: Double
  ) -> TimeInterval {
    duration > 0 ? seconds.truncatingRemainder(dividingBy: duration) : 0
  }

  func wear(_ name: String) {
    guard name != pattern else { return }
    pattern = name
    for dot in dots { dot.removeFromSuperlayer() }
    strip = DotStrip(in: .main, named: name)
    dots = strip?.dots.map { _ in CALayer() } ?? []
    for dot in dots { layer.addSublayer(dot) }
    color()
    setNeedsLayout()
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    guard let strip else { return }
    let scale = bounds.width / strip.side
    for (layer, dot) in zip(dots, strip.dots) {
      layer.frame = dot.frame.applying(CGAffineTransform(scaleX: scale, y: scale))
      layer.cornerRadius = layer.bounds.width * Self.half
    }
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
    motion.timeOffset = Self.offset(at: Date().timeIntervalSince1970, over: duration)
    motion.repeatCount = .infinity
    motion.isRemovedOnCompletion = false
    return motion
  }

  private func color() {
    for layer in dots { layer.backgroundColor = ink.cgColor }
  }
}
