import Foundation

struct ShareRequest: Decodable, Equatable {
  let path: String
  let anchor: Frame

  var file: URL { URL(fileURLWithPath: path) }
}
