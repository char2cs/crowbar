import SwiftUI

enum PartGround {
  case glass, flat

  init(at textSize: DynamicTypeSize) {
    self = textSize.isAccessibilitySize ? .flat : .glass
  }
}
