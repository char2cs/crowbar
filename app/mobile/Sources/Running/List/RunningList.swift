import UIKit

final class RunningList: UIScrollView {
  private static let moves: TimeInterval = 0.3
  private static let fade: CGFloat = 14

  let nothing = UILabel()
  let edge = CAGradientLayer()
  var pull: () -> Void = {}
  private(set) var rows: [RunningPlan.Item: UIView] = [:]
  private let symbols: SymbolShelf
  private let strip: DotStrip?
  private let say: Message.Say
  private var content: RunningContent?
  private var colors: Palette?
  private var progress: CGFloat = 0

  var plan: RunningPlan {
    let metrics = UIFontMetrics(forTextStyle: .body)
    return RunningPlan(
      content: content,
      row: metrics.scaledValue(for: RunningPlan.usualRow, compatibleWith: traitCollection),
      heading: metrics.scaledValue(for: RunningPlan.usualHeading, compatibleWith: traitCollection)
    )
  }

  init(
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    self.symbols = symbols
    strip = DotStrip(in: .main)
    self.say = say
    super.init(frame: .zero)
    contentInsetAdjustmentBehavior = .never
    alwaysBounceVertical = false
    scrollsToTop = false
    nothing.textAlignment = .center
    addSubview(nothing)
    edge.colors = [UIColor.black.cgColor, UIColor.black.cgColor, UIColor.clear.cgColor]
    layer.mask = edge
    registerForTraitChanges(GlassText.traits) { (list: RunningList, _) in
      list.redraw()
    }
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func layoutSubviews() {
    super.layoutSubviews()
    let faded = Self.fade * min(max(progress, 0), 1)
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

  func show(_ next: RunningContent) {
    let isSameSpace = content?.space == next.space
    content = next
    let kept = Set(plan.lines(at: progress).map(\.item))
    let left = rows.filter { !kept.contains($0.key) }
    for item in left.keys { rows[item] = nil }
    for view in left.values where isSameSpace { slip(view) }
    for view in left.values where !isSameSpace { view.removeFromSuperview() }
    draw(next)
    guard isSameSpace else { return lay(at: progress) }
    UIView.animate(withDuration: Self.moves) { [weak self] in
      guard let self else { return }
      lay(at: progress)
    }
  }

  func follow(_ next: Palette) {
    colors = next
    redraw()
  }

  func lay(at value: CGFloat) {
    progress = value
    isScrollEnabled = value >= 1
    if value < 1 { contentOffset = .zero }
    let lines = plan.lines(at: value)
    for line in lines {
      guard let view = rows[line.item] else { continue }
      view.frame = CGRect(x: 0, y: line.top, width: bounds.width, height: line.height)
      view.alpha = line.opacity
      view.layoutIfNeeded()
    }
    let end = lines.last.map { $0.top + $0.height } ?? 0
    contentSize = CGSize(width: bounds.width, height: end)
    nothing.frame = CGRect(x: 0, y: 0, width: bounds.width, height: plan.row)
    nothing.alpha = content?.spaces.isEmpty == false ? 0 : min(max(value, 0), 1)
    setNeedsLayout()
  }

  private func redraw() {
    content.map(draw)
    lay(at: progress)
  }

  private func draw(_ content: RunningContent) {
    for space in content.spaces {
      let heading = rows[.heading(space.id)] as? RunningHeading ?? RunningHeading(frame: .zero)
      heading.show(space, colors: colors, symbols: symbols)
      hold(heading, as: .heading(space.id))
      for row in space.rows { drawRow(row) }
    }
    if let more = content.more {
      let view = rows[.more] as? RunningRowView ?? made(for: nil)
      view.words(more, colors: colors)
      hold(view, as: .more)
    }
    nothing.text = content.empty
    nothing.textColor = RunningRowView.ink(.muted, in: colors)
  }

  private func drawRow(_ row: RunningRow) {
    let view = rows[.row(row.id)] as? RunningRowView ?? made(for: row.id)
    view.show(row, colors: colors, symbols: symbols)
    hold(view, as: .row(row.id))
  }

  private func made(for row: String?) -> RunningRowView {
    let view = RunningRowView(strip: strip)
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
