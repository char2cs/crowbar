import Foundation

struct SeenPart: Encodable, Equatable {
  private static let unseen = CharacterSet.newlines
    .union(CharacterSet(charactersIn: "\u{200B}\u{FEFF}"))

  let id: String
  let label: String
  let role: String
  var value: String?
  var states: [String] = []
  let area: Area

  static func read(_ value: String) -> String {
    let end = value.lastIndex { !$0.unicodeScalars.allSatisfy(unseen.contains) }
    return end.map { String(value[...$0]) } ?? ""
  }
}
