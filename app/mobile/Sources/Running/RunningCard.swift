import UIKit

final class RunningCard: GlassLayer {
  private static let response: TimeInterval = 0.34
  private static let dimmed: CGFloat = 0.22
  private static let faded: TimeInterval = 0.25

  let surface = CardSurface(frame: .zero)
  let controls: CardControls
  let dim = UIControl()
  private(set) var progress: CGFloat = 0
  private(set) var rest = CardPull.Rest.closed
  private var motion: UIViewPropertyAnimator?
  private var drag: CardDrag?

  private var shape: CardShape {
    CardShape(screen: bounds.size, control: CardControls.height(for: traitCollection))
  }

  init(
    over host: UIView,
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    controls = CardControls(symbols: symbols, say: say)
    super.init(over: host)
    layer.zPosition = 0
    host.insertSubview(self, at: 0)
    isHidden = true
    dim.backgroundColor = .black
    dim.alpha = 0
    dim.isUserInteractionEnabled = false
    dim.isAccessibilityElement = false
    dim.addAction(UIAction { [weak self] _ in self?.settle(to: .closed) }, for: .touchUpInside)
    controls.chevron.addAction(
      UIAction { [weak self] _ in self?.settle(to: self?.rest == .closed ? .raised : .closed) },
      for: .primaryActionTriggered
    )
    addSubview(dim)
    addSubview(surface)
    surface.glass.contentView.addSubview(controls)
    drag = CardDrag(on: self)
    announce()
    registerForTraitChanges(GlassText.traits, action: #selector(setNeedsLayout))
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    dim.frame = bounds
    guard motion?.state != .active else { return }
    stand(at: rest.rawValue)
  }

  func show(_ request: NewThreadRequest) {
    controls.show(request.title)
    isHidden = false
    UIView.performWithoutAnimation {
      setNeedsLayout()
      layoutIfNeeded()
    }
  }

  func hide() {
    isHidden = true
  }

  func follow(_ colors: Palette) {
    surface.ground.backgroundColor = colors.surface.ink
    controls.follow(colors.onAccent.ink)
  }

  func grab() -> CardPull {
    let shape = shape
    if motion?.state == .active, let seen = surface.layer.presentation()?.frame.height {
      motion?.stopAnimation(true)
      stand(at: shape.progress(of: seen))
    }
    return CardPull(start: rest, caught: progress, travel: shape.travel)
  }

  func stand(at value: CGFloat) {
    place(value)
    controls.fade(from: value, to: value)
  }

  func settle(
    to next: CardPull.Rest,
    push: CGFloat = 0
  ) {
    motion?.stopAnimation(true)
    let from = progress
    rest = next
    announce()
    guard !UIAccessibility.isReduceMotionEnabled else { return crossFade(to: next) }
    let spring = UISpringTimingParameters(
      duration: Self.response,
      bounce: 0,
      initialVelocity: CGVector(dx: 0, dy: push)
    )
    let settling = UIViewPropertyAnimator(duration: Self.response, timingParameters: spring)
    settling.addAnimations { [self] in
      place(next.rawValue)
      controls.fade(from: from, to: next.rawValue)
    }
    motion = settling
    settling.startAnimation()
  }

  private func crossFade(to next: CardPull.Rest) {
    UIView.transition(with: self, duration: Self.faded, options: .transitionCrossDissolve) {
      [weak self] in self?.stand(at: next.rawValue)
    }
  }

  override func accessibilityPerformEscape() -> Bool {
    guard rest == .raised else { return false }
    settle(to: .closed)
    return true
  }

  private func place(_ value: CGFloat) {
    progress = value
    let shape = shape
    surface.frame = shape.frame(at: value)
    surface.layoutIfNeeded()
    controls.frame = CGRect(
      x: CardShape.inset,
      y: surface.bounds.height - CardShape.inset - shape.control,
      width: surface.bounds.width - CardShape.inset - CardShape.inset,
      height: shape.control
    )
    controls.layoutIfNeeded()
    controls.turn(value)
    surface.fill(value)
    dim.alpha = min(max(value, 0), 1) * Self.dimmed
  }

  private func announce() {
    let isRaised = rest == .raised
    dim.isUserInteractionEnabled = isRaised
    accessibilityViewIsModal = isRaised
    controls.chevron.accessibilityLabel = isRaised ? "Show less" : "Show every working thread"
  }
}
