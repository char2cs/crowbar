import UIKit

final class RunningCard: GlassLayer {
  private static let dimmed: CGFloat = 0.22
  private static let searchTop: CGFloat = 20
  private static let searchSide: CGFloat = 14
  private static let underSearch: CGFloat = 4
  private static let carded: CGFloat = 20

  let surface = CardSurface(frame: .zero)
  let controls: CardControls
  let list: RunningList
  let search: CardSearch
  let label = CardLabel(frame: .zero)
  let probe = UIView()
  let dim = UIControl()
  let floor = UIView()
  var order = CardOrder(header: nil)
  var moves: () -> RunningMotion = { .chosen() }
  private(set) var progress: CGFloat = 0
  private(set) var rest = CardPull.Rest.closed
  private let say: Message.Say
  private var spot: RunningPlace?
  private var computer: String?
  private var told: Message?
  private(set) var motion: UIViewPropertyAnimator?
  private var drag: CardDrag?

  private var page: CGRect {
    var page = spot?.page.rect ?? bounds
    if isTyping { page.size.height = floor.frame.maxY - page.minY }
    return page
  }

  private var isTyping: Bool {
    search.field.isFirstResponder && floor.frame.height > 0 && floor.frame.maxY < bounds.maxY
  }

  private var shape: CardShape {
    CardShape(
      screen: page.size,
      control: CardControls.height(at: CGFloat(list.text.scale)),
      rows: list.plan(across: page.width - Self.carded).closedHeight,
      head: list.head
    )
  }

  init(
    over host: UIView,
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    self.say = say
    controls = CardControls(symbols: symbols, say: say)
    list = RunningList(symbols: symbols, say: say)
    search = CardSearch(symbols: symbols, say: say)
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
    controls.chevron.accessibilityLabel = "Show every working thread"
    list.pull = { [weak self] in self?.settle(to: .raised) }
    layFloor(above: host.keyboardLayoutGuide)
    probe.isUserInteractionEnabled = false
    probe.cornerConfiguration = .uniformCorners(radius: .containerConcentric(minimum: nil))
    for part in [probe, dim, surface] { addSubview(part) }
    for part in [list, search, label] { surface.glass.contentView.addSubview(part) }
    surface.addSubview(controls)
    drag = CardDrag(on: self)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    dim.frame = page
    guard motion?.state != .active else { return }
    stand(at: progress)
  }

  func show(_ content: RunningContent) {
    let isElsewhere = computer.map { $0 != content.computer } ?? false
    computer = content.computer
    let isStanding = !isHidden
    let scale = CGFloat(content.text.scale)
    controls.show(content.newThread, at: scale)
    search.show(content.search, at: scale)
    label.show(content.heading, at: scale)
    list.show(content)
    isHidden = false
    setNeedsLayout()
    let isHeld = drag?.isHeld == true
    guard !isHeld, isStanding || isElsewhere else { return layoutIfNeeded() }
    settle(to: isElsewhere ? .closed : rest)
  }

  func withdraw() {
    endEditing(true)
    isHidden = true
  }

  func move(_ next: RunningPlace) {
    spot = next
    isHidden = false
    alpha = next.opacity
    layer.mask = CardCut.mask(for: next)
    surface.ground.weigh(come: next.come, veil: next.veil)
    setNeedsLayout()
    layoutIfNeeded()
  }

  func follow(_ colors: Palette) {
    surface.ground.backgroundColor = colors.surface.ink
    controls.follow(colors.onAccent.ink)
    list.follow(colors)
    search.follow(colors)
    label.follow(colors)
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
    dim.isUserInteractionEnabled = next == .raised
    accessibilityViewIsModal = next == .raised
    controls.chevron.accessibilityLabel =
      next == .raised ? "Show less" : "Show every working thread"
    if next == .closed { search.rest() }
    tell()
    if next == .raised { order.raise(self) }
    motion = CardSpring.run(on: self, push: push, motion: moves()) { [weak self] in
      self?.place(next.rawValue)
      self?.controls.fade(from: from, to: next.rawValue)
    }
    if next == .closed { order.lower(self, after: motion) }
  }

  override func accessibilityPerformEscape() -> Bool {
    guard rest == .raised else { return false }
    settle(to: .closed)
    return true
  }

  private func layFloor(above keyboard: UILayoutGuide) {
    floor.isHidden = true
    floor.translatesAutoresizingMaskIntoConstraints = false
    addSubview(floor)
    NSLayoutConstraint.activate([
      floor.topAnchor.constraint(equalTo: topAnchor),
      floor.bottomAnchor.constraint(equalTo: keyboard.topAnchor),
    ])
  }

  private func place(_ value: CGFloat) {
    progress = value
    if value > 0 { order.raise(self) }
    let shape = shape
    surface.corner = concentric()
    surface.frame = shape.frame(at: value).offsetBy(dx: page.minX, dy: page.minY)
    surface.layoutIfNeeded()
    let full = spot?.page.rect ?? bounds
    surface.ground.frame = full.offsetBy(dx: -surface.frame.minX, dy: -surface.frame.minY)
    surface.ground.layoutIfNeeded()
    let raised = min(max(value, 0), 1)
    controls.isHidden = isTyping
    layTheList(at: value, raised: raised, in: shape)
    layTheControls(tall: shape.control)
    controls.turn(value)
    surface.fill(value)
    dim.alpha = raised * Self.dimmed
    tell()
  }

  private func layTheList(
    at value: CGFloat,
    raised: CGFloat,
    in shape: CardShape
  ) {
    let (width, height) = (surface.bounds.width, surface.bounds.height)
    let tall = CardControls.height(at: CGFloat(list.text.scale))
    let crowned = CardShape.above + shape.head
    let sought = shape.head > 0 ? crowned : Self.searchTop
    let under = sought + tall + Self.underSearch
    let top = crowned + (under - crowned) * raised
    let word = CardLabel.height(at: CGFloat(list.text.scale))
    label.frame = CGRect(x: 0, y: CardShape.above, width: width, height: word)
    CardFade.set(label, to: shape.head > 0 ? 1 : 0)
    let bottom = height - (isTyping ? CardShape.edge : shape.control + CardShape.below)
    list.frame = CGRect(x: 0, y: top, width: width, height: max(0, bottom - top))
    list.lay(at: value)
    search.frame = CGRect(
      x: Self.searchSide,
      y: sought,
      width: width - Self.searchSide - Self.searchSide,
      height: tall
    )
    let found = CardFade.late(raised)
    CardFade.set(search, to: found)
    search.accessibilityElementsHidden = found == 0
  }

  private func concentric() -> CGFloat {
    let edge = CardShape.edge
    let width = max(0, bounds.width - edge - edge)
    let height = max(0, bounds.height - edge - edge)
    probe.frame = CGRect(x: edge, y: edge, width: width, height: height)
    probe.layoutIfNeeded()
    let round = probe.effectiveRadius(corner: .bottomLeft)
    return round > 0 ? round : CardShape.corner
  }

  private func layTheControls(tall control: CGFloat) {
    controls.frame = CGRect(
      x: CardShape.inset,
      y: surface.bounds.height - CardShape.inset - control,
      width: surface.bounds.width - CardShape.inset - CardShape.inset,
      height: control
    )
    controls.layoutIfNeeded()
  }

  private func tell() {
    let next = Message.runningStands(height: Double(shape.closed), raised: rest == .raised)
    guard told != next, !isHidden else { return }
    told = next
    say(next)
  }
}
