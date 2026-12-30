import UIKit

@MainActor
final class Presence: NSObject {
  private let say: Message.Say

  init(say: @escaping Message.Say) {
    self.say = say
    super.init()
    let center = NotificationCenter.default
    center.addObserver(
      self,
      selector: #selector(leave),
      name: UIApplication.didEnterBackgroundNotification,
      object: nil
    )
    center.addObserver(
      self,
      selector: #selector(comeBack),
      name: UIApplication.willEnterForegroundNotification,
      object: nil
    )
  }

  @objc private func leave() { say(.leave) }

  @objc private func comeBack() { say(.return) }
}
