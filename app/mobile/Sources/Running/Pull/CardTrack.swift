import UIKit

final class CardTrack: UIView {
  private static let turn: Double = 2
  private static let critical: Double = 2

  var step: (CGFloat) -> Void = { _ in }
  private(set) var progress: CGFloat = 0
  private var arrived: (() -> Void)?

  override class var layerClass: AnyClass { CardTrackLayer.self }

  private var track: CardTrackLayer? { layer as? CardTrackLayer }

  var isMoving: Bool { layer.animation(forKey: CardTrackLayer.key) != nil }

  var shown: CGFloat? { (layer.presentation() as? CardTrackLayer)?.progress }

  func move(to value: CGFloat) {
    stop()
    write(value)
    progress = value
    step(value)
  }

  func run(
    to end: CGFloat,
    push: CGFloat,
    after done: @escaping () -> Void
  ) {
    stop()
    let start = progress
    write(end)
    arrived = done
    guard window != nil, superview?.isHidden == false else { return arrive() }
    CATransaction.begin()
    CATransaction.setCompletionBlock { [weak self] in
      MainActor.assumeIsolated { self?.arrive() }
    }
    layer.add(spring(from: start, to: end, push: push), forKey: CardTrackLayer.key)
    CATransaction.commit()
  }

  func stop() {
    arrived = nil
    layer.removeAnimation(forKey: CardTrackLayer.key)
    write(progress)
  }

  func finish() {
    layer.removeAnimation(forKey: CardTrackLayer.key)
    arrive()
  }

  override func display(_ layer: CALayer) {
    guard isMoving, let shown else { return }
    place(at: shown)
  }

  private func arrive() {
    guard !isMoving, let done = arrived, let end = track?.progress else { return }
    arrived = nil
    place(at: end)
    done()
  }

  private func place(at value: CGFloat) {
    CATransaction.begin()
    CATransaction.setDisableActions(true)
    progress = value
    step(value)
    CATransaction.commit()
  }

  private func write(_ value: CGFloat) {
    CATransaction.begin()
    CATransaction.setDisableActions(true)
    track?.progress = value
    CATransaction.commit()
  }

  private func spring(
    from start: CGFloat,
    to end: CGFloat,
    push: CGFloat
  ) -> CASpringAnimation {
    let pulse = Self.turn * Double.pi / CardSpring.response
    let spring = CASpringAnimation(keyPath: CardTrackLayer.key)
    spring.fromValue = start
    spring.toValue = end
    spring.mass = 1
    spring.stiffness = pulse * pulse
    spring.damping = Self.critical * pulse
    spring.initialVelocity = push
    spring.duration = spring.settlingDuration
    return spring
  }
}
