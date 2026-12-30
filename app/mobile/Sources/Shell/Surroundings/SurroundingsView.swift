import GameController
import UIKit

final class SurroundingsView: UIView {
  private static let notices: [Notification.Name] = [
    UIAccessibility.reduceMotionStatusDidChangeNotification,
    .GCKeyboardDidConnect,
    .GCKeyboardDidDisconnect,
  ]

  private static let traits: [UITrait] = [
    UITraitUserInterfaceStyle.self,
    UITraitPreferredContentSizeCategory.self,
    UITraitAccessibilityContrast.self,
    UITraitLegibilityWeight.self,
  ]

  private let say: Message.Say
  private var last: Surroundings?

  init(
    in host: UIView,
    say: @escaping Message.Say
  ) {
    self.say = say
    super.init(frame: host.bounds)
    isUserInteractionEnabled = false
    autoresizingMask = [.flexibleWidth, .flexibleHeight]
    host.insertSubview(self, at: 0)
    registerForTraitChanges(Self.traits, action: #selector(look))
    for notice in Self.notices {
      NotificationCenter.default.addObserver(
        self,
        selector: #selector(look),
        name: notice,
        object: nil
      )
    }
    look()
  }

  @available(*, unavailable)
  required init?(coder: NSCoder) { nil }

  override func safeAreaInsetsDidChange() {
    super.safeAreaInsetsDidChange()
    look()
  }

  @objc private func look() {
    let now = Surroundings(around: self)
    guard now != last else { return }
    last = now
    say(.surroundings(now))
  }
}
