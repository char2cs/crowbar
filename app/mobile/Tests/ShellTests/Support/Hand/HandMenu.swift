import UIKit

final class HandMenu: UIContextMenuInteraction {
  private(set) var dismissals = 0

  override func dismissMenu() {
    dismissals += 1
  }
}
