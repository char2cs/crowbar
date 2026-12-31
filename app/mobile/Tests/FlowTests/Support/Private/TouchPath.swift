import XCTest

@MainActor
enum TouchPath {
  private typealias Object = Unmanaged<AnyObject>
  private typealias Start = @convention(c) (Object, Selector, CGPoint, Double) -> Object
  private typealias StartTyping = @convention(c) (Object, Selector) -> Object
  private typealias Move = @convention(c) (AnyObject, Selector, CGPoint, Double) -> Void
  private typealias Lift = @convention(c) (AnyObject, Selector, Double) -> Void
  private typealias Write =
    @convention(c) (
      AnyObject, Selector, NSString, Double, UInt64, Bool
    ) -> Void

  private static let name = "XCPointerEventPath"
  private static let lettersInASecond: UInt64 = 20

  static func moving(_ finger: Finger) throws -> NSObject {
    let steps = try finger.steps()
    guard let first = steps.first, let last = steps.last else {
      throw Problem(what: "A finger needs a point where it comes down")
    }
    let path = try PrivateObject.make(name) { empty in
      let begin = "initForTouchAtPoint:offset:"
      let start = try PrivateObject.method(begin, of: empty, as: Start.self)
      return start.call(empty, start.selector, first.point, first.time)
    }
    let move = try PrivateObject.method("moveToPoint:atOffset:", of: path, as: Move.self)
    for step in steps.dropFirst() { move.call(path, move.selector, step.point, step.time) }
    let lift = try PrivateObject.method("liftUpAtOffset:", of: path, as: Lift.self)
    lift.call(path, lift.selector, last.time)
    return path
  }

  static func typing(_ text: String) throws -> NSObject {
    let path = try PrivateObject.make(name) { empty in
      let start = try PrivateObject.method("initForTextInput", of: empty, as: StartTyping.self)
      return start.call(empty, start.selector)
    }
    let type = "typeText:atOffset:typingSpeed:shouldRedact:"
    let write = try PrivateObject.method(type, of: path, as: Write.self)
    write.call(path, write.selector, text as NSString, 0, lettersInASecond, false)
    return path
  }
}
