@MainActor
final class CoverEnd {
  enum Way {
    case reached
    case dropped
  }

  private var told: (@MainActor (Way) -> Void)?

  init(_ told: @escaping @MainActor (Way) -> Void) {
    self.told = told
  }

  isolated deinit { tell(.dropped) }

  func reach() {
    tell(.reached)
  }

  func forget() {
    told = nil
  }

  private func tell(_ way: Way) {
    let told = told
    self.told = nil
    told?(way)
  }
}
