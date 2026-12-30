import XCTest

@MainActor
struct Patience {
  typealias Check = @MainActor () -> Bool

  let seconds: Double

  func lasts(until isTrue: @escaping Check) -> Bool {
    let predicate = NSPredicate { _, _ in MainActor.assumeIsolated { isTrue() } }
    let expectation = XCTNSPredicateExpectation(predicate: predicate, object: nil)
    return XCTWaiter().wait(for: [expectation], timeout: seconds) == .completed
  }
}
