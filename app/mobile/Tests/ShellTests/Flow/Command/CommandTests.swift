import Foundation
import XCTest

final class CommandTests: XCTestCase {
  private func check(_ cases: [(text: String, want: Command)]) throws {
    for (text, want) in cases {
      XCTAssertEqual(try JSONDecoder().decode(Command.self, from: Data(text.utf8)), want)
    }
  }

  func testTheRunnersWordsBecomeCommands() throws {
    let back = Target(id: "back")
    let drag = Finger(
      starts: nil,
      speed: 400,
      points: [FingerPoint(across: 1, down: 2, rests: 0.5), FingerPoint(across: 3, down: 4)]
    )
    let points = #"[{"x":1,"y":2,"rests":0.5},{"x":3,"y":4}]"#
    try check([
      (#"{"app":{"_0":{"launch":{"arguments":["-a"]}}}}"#, .app(.launch(arguments: ["-a"]))),
      (#"{"app":{"_0":{"turn":{"way":"left"}}}}"#, .app(.turn(way: .left))),
      (#"{"touch":{"_0":{"tap":{"target":{"id":"back"}}}}}"#, .touch(.tap(target: back))),
      (
        #"{"touch":{"_0":{"carry":{"target":{"id":"back"},"end":{"x":1,"y":2,"lies":1}}}}}"#,
        .touch(.carry(target: back, end: FingerPoint(across: 1, down: 2, lies: 1)))
      ),
      (
        #"{"touch":{"_0":{"move":{"fingers":[{"speed":400,"points":\#(points)}]}}}}"#,
        .touch(.move(fingers: [drag]))
      ),
      (
        #"{"keys":{"_0":{"press":{"key":"k","holding":["command"]}}}}"#,
        .keys(.press(key: "k", holding: [.command]))
      ),
      (#"{"keys":{"_0":{"erase":{"count":3}}}}"#, .keys(.erase(count: 3))),
      (
        #"{"look":{"_0":{"expect":{"target":{"id":"back"},"wish":"gone"}}}}"#,
        .look(.expect(target: back, wish: .gone))
      ),
      (#"{"look":{"_0":{"expectText":{"text":"Hi"}}}}"#, .look(.expectText(text: "Hi"))),
    ])
  }
}
