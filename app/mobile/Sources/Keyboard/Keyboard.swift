import UIKit

final class Keyboard: NSObject, UIGestureRecognizerDelegate {
  private static let notices = [
    UIResponder.keyboardWillChangeFrameNotification,
    UIResponder.keyboardWillHideNotification,
  ]

  let pull = UIPanGestureRecognizer()
  private weak var host: UIView?
  private let row: KeyRow
  private let room: KeyboardRoom
  private let say: Message.Say
  private var motion: KeyboardMotion?
  private var told: KeyboardMove?

  init(
    under host: UIView,
    from guide: UILayoutGuide,
    say: @escaping Message.Say
  ) {
    self.host = host
    self.say = say
    row = KeyRow(in: host, above: guide, say: say)
    room = KeyboardRoom(in: host, from: guide)
    super.init()
    room.changed = { [weak self] in self?.tell() }
    pull.addTarget(self, action: #selector(pulled))
    pull.cancelsTouchesInView = false
    pull.delaysTouchesEnded = false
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

  func follow(_ words: UIColor) {
    row.follow(words)
  }

  func hide() {
    host?.window?.endEditing(true)
  }

  @objc private func moves(_ note: Notification) {
    motion = KeyboardMotion(note) ?? motion
    room.setNeedsLayout()
  }

  private func tell() {
    guard let host, let motion else { return }
    let covered = room.bounds.height
    let keys = covered > 0 ? row.height : 0
    row.isHidden = keys == 0
    let move = KeyboardMove(motion, to: covered + keys, over: host)
    guard move != told else { return }
    told = move
    say(.keyboard(move))
  }

  @objc func pulled(_ pull: UIPanGestureRecognizer) {
    guard let host, let told, told.height > 0, pull.state == .began else { return }
    let speed = pull.velocity(in: host)
    guard speed.y > abs(speed.x) else { return }
    hide()
    say(.keyboardPutAway)
  }

  func gestureRecognizer(
    _ gesture: UIGestureRecognizer,
    shouldRecognizeSimultaneouslyWith other: UIGestureRecognizer
  ) -> Bool { true }
}
