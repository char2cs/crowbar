import XCTest

@testable import Crowbar

final class ModelsContentTests: XCTestCase {
  func testTheListIsNarrowedByWhatIsWritten() throws {
    let models: ModelsContent = try Contract.read("sheets", "models")
    let all = models.providers.count
    let cases = [("", all), ("  ", all), ("nothing like it", 0)]
    for (query, count) in cases {
      XCTAssertEqual(models.providers(matching: query).count, count, query)
    }
  }

  func testAModelIsChosenOnlyAtItsOwnProvider() throws {
    let models: ModelsContent = try Contract.read("sheets", "models")
    let provider = try XCTUnwrap(models.providers.first { $0.id == models.provider })
    let other = ModelProvider(id: "other", title: "Other", icon: nil, models: provider.models)
    XCTAssertEqual(models.chosen(in: provider), models.model)
    XCTAssertNil(models.chosen(in: other))
  }
}
