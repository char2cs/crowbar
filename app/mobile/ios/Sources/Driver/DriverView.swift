import UIKit

final class DriverView: UIView {
  private static let rest = "crowbar.rest"

  private let ask: Message.Ask
  private lazy var quiet = UIAccessibilityElement(accessibilityContainer: self)
  private var kept: [String: UIAccessibilityElement] = [:]

  init(
    over host: UIView,
    ask: @escaping Message.Ask
  ) {
    self.ask = ask
    super.init(frame: host.bounds)
    isUserInteractionEnabled = false
    autoresizingMask = [.flexibleWidth, .flexibleHeight]
    host.insertSubview(self, at: 0)
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override var accessibilityElements: [Any]? {
    get { found() }
    set {}
  }

  override var automationElements: [Any]? {
    get { found() + [quiet] }
    set {}
  }

  func follow(_ list: ElementList) {
    take(list)
    UIAccessibility.post(notification: .layoutChanged, argument: nil)
  }

  private func found() -> [UIAccessibilityElement] {
    let answer = ask(.findElements)
    guard let list = try? JSONDecoder().decode(ElementList.self, from: answer) else { return [] }
    return take(list)
  }

  @discardableResult
  private func take(_ list: ElementList) -> [UIAccessibilityElement] {
    let known = kept
    let elements = list.items.map { item in
      let element = known[item.id] ?? UIAccessibilityElement(accessibilityContainer: self)
      item.dress(element)
      return element
    }
    let pairs = zip(list.items.map(\.id), elements)
    kept = Dictionary(pairs) { first, _ in first }
    quiet.accessibilityIdentifier = Self.rest
    quiet.accessibilityValue = String(list.timesAtRest)
    quiet.accessibilityFrameInContainerSpace = CGRect(x: 0, y: 0, width: 1, height: 1)
    return elements
  }
}
