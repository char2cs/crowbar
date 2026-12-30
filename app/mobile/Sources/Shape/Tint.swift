import SwiftUI
import UIKit

struct Tint: Decodable, Equatable {
  let red: Double
  let green: Double
  let blue: Double
  let alpha: Double

  var color: Color { Color(.sRGB, red: red, green: green, blue: blue, opacity: alpha) }
  var ink: UIColor { UIColor(red: red, green: green, blue: blue, alpha: alpha) }
}
