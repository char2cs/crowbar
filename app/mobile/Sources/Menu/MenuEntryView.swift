import SwiftUI

struct MenuEntryView: View {
  let entry: MenuEntry
  let menu: String
  let say: Message.Say
  @Environment(SymbolShelf.self) private var shelf

  var body: some View {
    shaped.disabled(!entry.enabled)
  }

  @ViewBuilder private var shaped: some View {
    switch entry.groups {
    case .some(let groups):
      Menu {
        AnyView(MenuGroups(groups: groups, menu: menu, say: say))
      } label: {
        label
      }
    case .none:
      Button(role: entry.role == .dangerous ? .destructive : nil, action: choose) { label }
    }
  }

  private var choose: () -> Void { { say(.pickEntry(menu: menu, entry: entry.id)) } }

  private var label: some View {
    Label {
      Text(entry.title)
      entry.detail.map { Text($0) }
    } icon: {
      image.map { Image(uiImage: $0) }
    }
  }

  private var image: UIImage? {
    entry.icon.flatMap { shelf.image($0, side: SymbolSize.large) }
  }
}
