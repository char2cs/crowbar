import Foundation
import XCTest

final class OrderTests: XCTestCase {
  func testAnOrderSaysWhetherTheAppWillMove() throws {
    let cases: [(settles: String, want: Settling)] = [("rest", .rest), ("still", .still)]
    for (settles, want) in cases {
      let command = #"{"app":{"_0":{"leave":{}}}}"#
      let text = #"{"id":1,"settles":"\#(settles)","patience":20,"command":\#(command)}"#
      let order = try JSONDecoder().decode(Order.self, from: Data(text.utf8))
      XCTAssertEqual(order, Order(id: 1, settles: want, patience: 20, command: .app(.leave)))
    }
  }
}
