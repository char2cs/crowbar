import UIKit

struct Insets: Encodable, Equatable {
  let top: Double
  let left: Double
  let bottom: Double
  let right: Double

  init(_ insets: UIEdgeInsets) {
    top = insets.top
    left = insets.left
    bottom = insets.bottom
    right = insets.right
  }
}
