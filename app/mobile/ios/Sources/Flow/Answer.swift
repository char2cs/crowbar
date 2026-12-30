import Foundation

struct Answer: Encodable, Equatable {
  var id: Int?
  var timesAtRest: Int?
  var screen: Screen?
  var picture: Data?
  var problem: String?
  var warnings: [String]?
}
