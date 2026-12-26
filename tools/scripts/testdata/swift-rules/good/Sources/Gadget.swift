import Foundation

public struct Gadget {
  let clicks: Int

  func clicked() -> Gadget {
    Gadget(clicks: clicks + 1)
  }
}
