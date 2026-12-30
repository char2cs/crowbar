import Foundation
import XCTest

enum Contract {
  static func list(_ name: String) throws -> [Any] {
    let file = URL(fileURLWithPath: #filePath)
      .deletingLastPathComponent()
      .deletingLastPathComponent()
      .deletingLastPathComponent()
      .appendingPathComponent("Contract/sheet.json")
    let lists = try JSONSerialization.jsonObject(with: Data(contentsOf: file))
    return try XCTUnwrap((lists as? [String: Any])?[name] as? [Any])
  }

  static func names(_ name: String) throws -> Set<String> {
    Set(try list(name).compactMap { $0 as? String })
  }

  static func kinds(_ name: String) throws -> Set<String> {
    Set(try fields(name).compactMap { $0["kind"] as? String })
  }

  static func examples(_ name: String) throws -> [Data] {
    try fields(name).map { try JSONSerialization.data(withJSONObject: $0) }
  }

  static func example(
    _ name: String,
    _ kind: String
  ) throws -> Data {
    let found = try fields(name).first { $0["kind"] as? String == kind }
    return try JSONSerialization.data(withJSONObject: XCTUnwrap(found))
  }

  static func read<Part: Decodable>(
    _ name: String,
    _ kind: String
  ) throws -> Part {
    try JSONDecoder().decode(Part.self, from: example(name, kind))
  }

  private static func fields(_ name: String) throws -> [[String: Any]] {
    try list(name).compactMap { $0 as? [String: Any] }
  }
}
