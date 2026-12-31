import XCTest

@testable import Crowbar

final class ModelProviderTests: XCTestCase {
  func testAProviderKeepsTheModelsThatMatchOrAllWhenItsNameDoes() throws {
    let models: ModelsContent = try Contract.read("sheets", "models")
    let provider = try XCTUnwrap(models.providers.first)
    let all = provider.models.map(\.id)
    let cases: [(String, [String]?)] = [
      (provider.title.uppercased(), all),
      (provider.models[0].title.lowercased(), [all[0]]),
      ("nothing like it", nil),
    ]
    for (needle, found) in cases {
      XCTAssertEqual(provider.narrowed(to: needle)?.models.map(\.id), found, needle)
    }
  }
}
