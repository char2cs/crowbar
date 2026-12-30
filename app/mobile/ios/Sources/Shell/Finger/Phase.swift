import UIKit

enum Phase: String, Encodable {
  case began, moved, ended, cancelled

  init?(_ state: UIGestureRecognizer.State) {
    switch state {
    case .began: self = .began
    case .changed: self = .moved
    case .ended: self = .ended
    case .cancelled: self = .cancelled
    default: return nil
    }
  }
}
