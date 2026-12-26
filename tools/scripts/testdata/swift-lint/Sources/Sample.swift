import UIKit
import Foundation

struct Sample {
  static var total = 0

  func first(values: [Int], enabled: Bool) -> Int {
    if enabled {
      return values.first!
    }
    else {
      return 0  // narrative
    }
  }
}
