import UIKit

final class HeaderView: UIView {
  private static let aboveWebPages: CGFloat = 1

  private let symbols: SymbolShelf
  private let say: Message.Say
  private var shown: [String: HeaderButton] = [:]

  init(
    over host: UIView,
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    self.symbols = symbols
    self.say = say
    super.init(frame: host.bounds)
    autoresizingMask = [.flexibleWidth, .flexibleHeight]
    layer.zPosition = Self.aboveWebPages
    host.addSubview(self)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override var accessibilityElements: [Any]? {
    get { [] }
    set {}
  }

  override func accessibilityPerformEscape() -> Bool {
    say(.escape)
    return true
  }

  override func point(
    inside point: CGPoint,
    with event: UIEvent?
  ) -> Bool {
    subviews.contains { $0.isUserInteractionEnabled && $0.frame.contains(point) }
  }

  func follow(_ items: [HeaderItem]) {
    let spots = Set(items.map(\.spot))
    for (spot, button) in shown where !spots.contains(spot) {
      shown[spot] = nil
      button.leave()
    }
    items.forEach(show)
  }

  func button(_ id: String) -> UIButton? {
    shown.values.map(\.button).first { $0.accessibilityIdentifier == id }
  }

  private func show(_ item: HeaderItem) {
    if let kept = shown[item.spot] { return kept.show(item) }
    let button = HeaderButton(in: self, symbols: symbols, say: say)
    shown[item.spot] = button
    button.show(item)
    button.come()
  }
}
