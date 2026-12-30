import UIKit

@MainActor
struct MenuMaker {
  let menu: String
  let symbols: SymbolShelf
  let say: Message.Say

  func menu(_ groups: [MenuGroup]) -> UIMenu {
    UIMenu(children: sections(groups))
  }

  private func sections(_ groups: [MenuGroup]) -> [UIMenuElement] {
    groups.map { group in
      UIMenu(
        title: group.title ?? "",
        options: .displayInline,
        children: group.entries.map(element)
      )
    }
  }

  private func element(_ entry: MenuEntry) -> UIMenuElement {
    let image = entry.icon.flatMap { symbols.image($0, side: SymbolSize.large) }
    if let groups = entry.groups, entry.enabled {
      let inner = UIMenu(title: entry.title, image: image, children: sections(groups))
      inner.subtitle = entry.detail
      return inner
    }
    let action = UIAction(
      title: entry.title,
      subtitle: entry.detail,
      image: image,
      attributes: attributes(entry)
    ) { _ in say(.pickEntry(menu: menu, entry: entry.id)) }
    action.accessibilityIdentifier = entry.id
    return action
  }

  private func attributes(_ entry: MenuEntry) -> UIMenuElement.Attributes {
    let danger: UIMenuElement.Attributes = entry.role == .dangerous ? .destructive : []
    return entry.enabled ? danger : danger.union(.disabled)
  }
}
