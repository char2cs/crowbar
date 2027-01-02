import XCTest

@testable import Crowbar

final class AddFileStateTests: XCTestCase {
  func testEachStateOfTheContractIsReadAndTheKindsAreTheSame() throws {
    let cases: [(String, AddFileState)] = [
      ("uploading", .uploading(percent: 40)), ("waiting", .waiting), ("done", .done),
      ("failed", .failed(retry: true)),
    ]
    for (kind, state) in cases {
      let read: AddFileState = try Contract.read("fileStates", kind)
      XCTAssertEqual(read, state)
    }
    XCTAssertEqual(AddFileState.variants.kinds, try Contract.kinds("fileStates"))
  }

  func testOnlyAFileThatWaitsHasAClock() {
    let others: [AddFileState] = [.uploading(percent: 0), .done, .failed(retry: false)]
    XCTAssertEqual(AddFileState.waiting.mark, .own(.clock))
    XCTAssertEqual(others.compactMap(\.mark), [])
  }
}
