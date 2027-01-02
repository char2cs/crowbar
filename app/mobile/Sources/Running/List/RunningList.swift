import UIKit

final class RunningList: UIScrollView {
  private static let moves: TimeInterval = 0.3
  private static let fade: CGFloat = 14
  private static let aside: CGFloat = 24
  private static let soon: CGFloat = 10

  let nothing = UILabel()
  let edge = CAGradientLayer()
  var pull: () -> Void = {}
  var motion: () -> RunningMotion = { .chosen() }
  var isHeld: () -> Bool = { false }
  private(set) var rows: [RunningPlan.Item: UIView] = [:]
  private let symbols: SymbolShelf
  private let say: Message.Say
  private var content: RunningContent?
  private var colors: Palette?
  private var progress: CGFloat = 0

  var text: RunningText { content?.text ?? .usual }

  var head: CGFloat {
    content?.heading == nil ? 0 : CardLabel.height(at: CGFloat(text.scale))
  }

  init(
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    self.symbols = symbols
    self.say = say
    super.init(frame: .zero)
    contentInsetAdjustmentBehavior = .never
    alwaysBounceVertical = false
    scrollsToTop = false
    nothing.textAlignment = .natural
    addSubview(nothing)
    edge.colors = [UIColor.black.cgColor, UIColor.black.cgColor, UIColor.clear.cgColor]
    layer.mask = edge
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    let faded = Self.fade * min(max(progress * Self.soon, 0), 1)
    let solid = bounds.height > faded ? 1 - faded / bounds.height : 1
    CATransaction.begin()
    CATransaction.setDisableActions(true)
    edge.frame = bounds
    edge.locations = [0, NSNumber(value: Double(solid)), 1]
    CATransaction.commit()
  }

  func row(at point: CGPoint) -> (id: String, view: UIView)? {
    for (item, view) in rows {
      guard case .row(let id) = item, view.alpha > 0, view.frame.contains(point) else { continue }
      return (id, view)
    }
    return nil
  }

  func plan(across width: CGFloat) -> RunningPlan {
    let text = text
    let listed = text.huge ? content?.spaces.flatMap(\.rows) ?? [] : []
    let tall = listed.map { ($0.id, RunningRowView.height(of: $0, across: width, in: text)) }
    return RunningPlan(
      content: content,
      row: RunningPlan.usualRow * CGFloat(text.scale),
      heading: RunningPlan.usualHeading * CGFloat(text.scale),
      tall: Dictionary(tall) { first, _ in first }
    )
  }

  func show(_ next: RunningContent) {
    let isSameSpace = content?.space == next.space
    content = next
    let kept = Set(plan(across: bounds.width).lines(at: progress).map(\.item))
    let gone = rows.filter { !kept.contains($0.key) }
    for item in gone.keys { rows[item] = nil }
    draw(next)
    let isAtOnce = !isSameSpace || isHeld()
    guard !isAtOnce else { return drop(gone.map(\.value)) }
    guard motion() == .spring else { return fade(gone.map(\.value)) }
    for view in gone.values { slip(view) }
    UIView.animate(withDuration: Self.moves) { [weak self] in
      guard let self else { return }
      lay(at: progress)
    }
  }

  func follow(_ next: Palette) {
    colors = next
    content.map(draw)
    lay(at: progress)
  }

  func lay(at value: CGFloat) {
    progress = value
    isScrollEnabled = value >= 1
    if value < 1 { contentOffset = .zero }
    let plan = plan(across: bounds.width)
    let lines = plan.lines(at: value)
    for line in lines {
      guard let view = rows[line.item] else { continue }
      view.frame = CGRect(x: 0, y: line.top, width: bounds.width, height: line.height)
      view.alpha = line.opacity
      view.layoutIfNeeded()
    }
    let end = lines.last { $0.item != .more }.map { $0.top + $0.height } ?? 0
    contentSize = CGSize(width: bounds.width, height: end)
    let across = max(0, bounds.width - Self.aside - Self.aside)
    nothing.frame = CGRect(x: Self.aside, y: 0, width: across, height: plan.row)
    nothing.alpha = content?.spaces.isEmpty == false ? 0 : min(max(value, 0), 1)
    setNeedsLayout()
  }

  private func drop(_ gone: [UIView]) {
    for view in gone { view.removeFromSuperview() }
    lay(at: progress)
  }

  private func fade(_ gone: [UIView]) {
    let crossing = UIView.AnimationOptions.transitionCrossDissolve
    UIView.transition(with: self, duration: Self.moves, options: crossing) { [weak self] in
      UIView.performWithoutAnimation { self?.drop(gone) }
    }
  }

  private func draw(_ content: RunningContent) {
    let style = RunningStyle(colors: colors, text: content.text)
    for space in content.spaces {
      let heading = rows[.heading(space.id)] as? RunningHeading ?? RunningHeading(frame: .zero)
      heading.show(space, in: style, symbols: symbols)
      hold(heading, as: .heading(space.id))
      for row in space.rows { drawRow(row, in: style) }
    }
    if let more = content.more {
      let view = rows[.more] as? RunningRowView ?? made(for: nil)
      view.words(more, in: style)
      hold(view, as: .more)
    }
    nothing.text = content.empty
    nothing.textColor = RunningRowView.ink(.neutral, in: colors)
  }

  private func drawRow(
    _ row: RunningRow,
    in style: RunningStyle
  ) {
    let view = rows[.row(row.id)] as? RunningRowView ?? made(for: row.id)
    view.show(row, in: style, symbols: symbols)
    hold(view, as: .row(row.id))
  }

  private func made(for row: String?) -> RunningRowView {
    let view = RunningRowView(frame: .zero)
    let tapped = UIAction { [weak self] _ in
      guard let row else { return self?.pull() ?? () }
      self?.say(.openRunning(row: row))
    }
    view.addAction(tapped, for: .touchUpInside)
    return view
  }

  private func hold(
    _ view: UIView,
    as item: RunningPlan.Item
  ) {
    guard rows[item] !== view else { return }
    rows[item] = view
    view.alpha = 0
    view.frame = CGRect(x: 0, y: 0, width: bounds.width, height: 0)
    addSubview(view)
  }

  private func slip(_ view: UIView) {
    UIView.animate(withDuration: Self.moves) {
      view.frame.size.height = 0
      view.alpha = 0
    } completion: { _ in
      view.removeFromSuperview()
    }
  }
}
