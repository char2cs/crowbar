import SwiftUI

struct MenuGroups: View {
  let groups: [MenuGroup]
  let menu: String
  let say: Message.Say

  var body: some View {
    ForEach(Array(groups.enumerated()), id: \.offset) { section($1) }
  }

  private var section: (MenuGroup) -> AnyView {
    { group in AnyView(Section(group.title ?? "") { ForEach(group.entries, content: entry) }) }
  }

  private var entry: (MenuEntry) -> MenuEntryView {
    { MenuEntryView(entry: $0, menu: menu, say: say) }
  }
}
