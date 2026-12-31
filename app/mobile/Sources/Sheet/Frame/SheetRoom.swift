import Observation
import UIKit

@MainActor
@Observable
final class SheetRoom {
  @ObservationIgnored weak var sheet: UISheetPresentationController?
  @ObservationIgnored private var needed: CGFloat = 0

  func need(_ height: CGFloat) {
    let height = height.rounded(.up)
    guard height != needed else { return }
    needed = height
    sheet?.animateChanges { sheet?.invalidateDetents() }
  }

  func height(
    over half: CGFloat,
    most: CGFloat
  ) -> CGFloat {
    min(most, max(half, needed))
  }
}
