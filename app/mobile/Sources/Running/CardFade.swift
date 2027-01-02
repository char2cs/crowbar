import UIKit

@MainActor
enum CardFade {
  private nonisolated static let twice: CGFloat = 2
  private nonisolated static let stood: CGFloat = 0.6

  nonisolated static func early(_ raised: CGFloat) -> CGFloat {
    max(0, 1 - raised * twice)
  }

  nonisolated static func slid(_ raised: CGFloat) -> CGFloat {
    min(1, max(0, raised) / stood)
  }

  nonisolated static func shown(_ raised: CGFloat) -> CGFloat {
    max(0, raised - stood) / (1 - stood)
  }

  nonisolated static func late(_ raised: CGFloat) -> CGFloat {
    max(0, raised * twice - 1)
  }
}
