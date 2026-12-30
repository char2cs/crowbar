import Foundation

struct ShareRequest: Decodable, Equatable {
  let text: String?
  let link: String?
  let file: SharedFile?
  let anchor: Frame

  var items: [Any] {
    let place = link.flatMap(URL.init(string:))
    let shared = file.map { URL(fileURLWithPath: $0.path) }
    return [text as Any?, place, shared].compactMap { $0 }
  }
}
