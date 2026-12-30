import UIKit

struct KeyboardMove: Encodable, Equatable {
  let height: Double
  let duration: Double
  let curve: UInt
  let holder: KeyboardHolder

  @MainActor
  init?(
    _ note: Notification,
    over host: UIView
  ) {
    guard let info = note.userInfo,
      let end = (info[UIResponder.keyboardFrameEndUserInfoKey] as? NSValue)?.cgRectValue
    else { return nil }
    let keyboard = host.convert(end, from: nil)
    let covered = max(0, host.bounds.maxY - keyboard.minY)
    height = note.name == UIResponder.keyboardWillHideNotification ? 0 : covered
    duration =
      info[UIResponder.keyboardAnimationDurationUserInfoKey] as? Double ?? Motion.keyboardDuration
    curve = info[UIResponder.keyboardAnimationCurveUserInfoKey] as? UInt ?? Motion.keyboardCurve
    holder = height > 0 ? KeyboardHolder(under: host) : .nobody
  }

  private init(
    height: Double,
    duration: Double,
    curve: UInt,
    holder: KeyboardHolder
  ) {
    self.height = height
    self.duration = duration
    self.curve = curve
    self.holder = holder
  }

  func with(row: Double) -> Self {
    guard height > 0 else { return self }
    return Self(height: height + row, duration: duration, curve: curve, holder: holder)
  }
}
