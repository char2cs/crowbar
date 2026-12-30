import UIKit

final class Keyboard: NSObject, UIGestureRecognizerDelegate {
  private static let notices = [
    UIResponder.keyboardWillChangeFrameNotification,
    UIResponder.keyboardWillHideNotification,
  ]

  let pull = UIPanGestureRecognizer()
  private weak var host: UIView?
  private let tell: (Message) -> Data
  private var last: KeyboardMove?

  init(
    under host: UIView,
    tell: @escaping (Message) -> Data
  ) {
    self.host = host
    self.tell = tell
    super.init()
    pull.addTarget(self, action: #selector(pulled))
    pull.cancelsTouchesInView = false
    pull.delegate = self
    host.addGestureRecognizer(pull)
    for notice in Self.notices {
      NotificationCenter.default.addObserver(
        self,
        selector: #selector(moves),
        name: notice,
        object: nil
      )
    }
  }

  @objc private func moves(_ note: Notification) {
    guard let host, let move = KeyboardMove(note, over: host), move != last else { return }
    last = move
    _ = tell(.keyboard(move))
  }

  @objc private func pulled() {
    guard let host, let last, last.height > 0, pull.state == .began else { return }
    let speed = pull.velocity(in: host)
    if speed.y > abs(speed.x) { host.window?.endEditing(true) }
  }

  func gestureRecognizer(
    _ gesture: UIGestureRecognizer,
    shouldRecognizeSimultaneouslyWith other: UIGestureRecognizer
  ) -> Bool { true }
}
