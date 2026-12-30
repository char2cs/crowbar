import Foundation

struct Frame: Decodable, Equatable {
  private enum CodingKeys: String, CodingKey {
    case width, height
    case left = "x"
    case top = "y"
  }

  let left: Double
  let top: Double
  let width: Double
  let height: Double

  var rect: CGRect { CGRect(x: left, y: top, width: width, height: height) }
}
