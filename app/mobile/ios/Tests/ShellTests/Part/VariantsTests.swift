import Foundation
import XCTest

@testable import Crowbar

final class VariantsTests: XCTestCase {
  private struct Line: DecodableWithConfiguration {
    let words: String

    init(
      from decoder: any Decoder,
      configuration: Variants<String>
    ) throws {
      words = try configuration.read(decoder)
    }
  }

  private struct Name: Decodable {
    let name: String
  }

  func testAKindIsReadByItsOwnLineAndAnyOtherIsRefused() throws {
    let variants = Variants<String>([
      "named": Variants.each(Name.self) { $0.name },
      "empty": Variants.only { "nothing" },
    ])
    let cases: [(String, String?)] = [
      (#"{"kind":"named","name":"first"}"#, "first"),
      (#"{"kind":"empty"}"#, "nothing"),
      (#"{"kind":"named"}"#, nil),
      (#"{"kind":"other"}"#, nil),
      (#"{"name":"first"}"#, nil),
    ]
    for (text, words) in cases {
      let json = Data(text.utf8)
      let line = try? JSONDecoder().decode(Line.self, from: json, configuration: variants)
      XCTAssertEqual(line?.words, words, text)
    }
    XCTAssertEqual(variants.kinds, ["named", "empty"])
  }
}
