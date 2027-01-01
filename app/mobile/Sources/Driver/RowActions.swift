import UIKit

@MainActor
struct RowActions {
  private static let dimmed = "dimmed"

  let row: HeldRow
  let say: Message.Say

  var all: [UIAccessibilityCustomAction] { actions(of: row.groups, in: nil) }

  private func actions(
    of groups: [MenuGroup],
    in menu: String?
  ) -> [UIAccessibilityCustomAction] {
    groups.flatMap(\.entries)
      .flatMap { entry in
        let name = [menu, entry.title].compactMap { $0 }.joined(separator: " ")
        guard let inner = entry.groups, entry.enabled else { return [action(entry, named: name)] }
        return actions(of: inner, in: name)
      }
  }

  private func action(
    _ entry: MenuEntry,
    named name: String
  ) -> UIAccessibilityCustomAction {
    let reasons = entry.enabled ? [] : [entry.detail, Self.dimmed].compactMap { $0 }
    let words = ([name] + reasons).joined(separator: ", ")
    return UIAccessibilityCustomAction(name: words) { _ in
      guard entry.enabled else { return false }
      say(.pickEntry(menu: row.id, entry: entry.id))
      return true
    }
  }
}
