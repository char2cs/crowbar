import XCTest

@testable import Crowbar

final class ShareRequestTests: XCTestCase {
  func testOnlyWhatIsThereIsShared() {
    let anchor = Frame(left: 0, top: 0, width: 1, height: 1)
    let file = SharedFile(path: "/tmp/plan.pdf", name: "plan.pdf")
    let link = "https://example.com/pull/7"
    let cases = [
      (ShareRequest(text: nil, link: nil, file: nil, anchor: anchor), 0),
      (ShareRequest(text: "Plan", link: nil, file: nil, anchor: anchor), 1),
      (ShareRequest(text: "Plan", link: link, file: nil, anchor: anchor), 2),
      (ShareRequest(text: "Plan", link: link, file: file, anchor: anchor), 3),
    ]
    for (request, count) in cases {
      XCTAssertEqual(request.items.count, count)
    }
    XCTAssertEqual(cases[3].0.items.last as? URL, URL(fileURLWithPath: file.path))
  }
}
