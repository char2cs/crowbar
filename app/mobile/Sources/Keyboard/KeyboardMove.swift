import UIKit

struct KeyboardMove: Encodable, Equatable {
  let height: Double
  let duration: Double
  let curve: UInt
  let holder: KeyboardHolder

  @MainActor
  init(
    _ motion: KeyboardMotion,
    to height: Double,
    over host: UIView
  ) {
    self.height = height
    duration = motion.duration
    curve = motion.curve
    holder = height > 0 ? KeyboardHolder(under: host) : .nobody
  }
}
