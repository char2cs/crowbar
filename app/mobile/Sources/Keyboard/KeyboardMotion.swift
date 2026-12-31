import UIKit

struct KeyboardMotion {
  let duration: Double
  let curve: UInt

  init?(_ note: Notification) {
    guard let info = note.userInfo else { return nil }
    duration =
      info[UIResponder.keyboardAnimationDurationUserInfoKey] as? Double ?? Motion.keyboardDuration
    curve = info[UIResponder.keyboardAnimationCurveUserInfoKey] as? UInt ?? Motion.keyboardCurve
  }
}
