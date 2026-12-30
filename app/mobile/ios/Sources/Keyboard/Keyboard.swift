import UIKit

final class Keyboard: NSObject, UIGestureRecognizerDelegate {
  private static let notices = [
    UIResponder.keyboardWillChangeFrameNotification,
    UIResponder.keyboardWillHideNotification,
  ]

  let pull = UIPanGestureRecognizer()
  private weak var host: UIView?
  private let row: KeyRow
  private let say: Message.Say
  private var bare: KeyboardMove?
  private var told: KeyboardMove?

  init(
    under host: UIView,
    say: @escaping Message.Say
  ) {
    self.host = host
    self.say = say
    row = KeyRow(in: host, say: say)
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

  func show(_ keys: [ActionButton]) {
    row.follow(keys)
    tell()
  }

  func hide() {
    host?.window?.endEditing(true)
  }

  @objc private func moves(_ note: Notification) {
    guard let host, let move = KeyboardMove(note, over: host) else { return }
    bare = move
    row.isHidden = move.height == 0
    tell()
  }

  private func tell() {
    guard let move = bare?.with(row: row.height), move != told else { return }
    told = move
    say(.keyboard(move))
  }

  @objc private func pulled() {
    guard let host, let told, told.height > 0, pull.state == .began else { return }
    let speed = pull.velocity(in: host)
    if speed.y > abs(speed.x) { hide() }
  }

  func gestureRecognizer(
    _ gesture: UIGestureRecognizer,
    shouldRecognizeSimultaneouslyWith other: UIGestureRecognizer
  ) -> Bool { true }
}
