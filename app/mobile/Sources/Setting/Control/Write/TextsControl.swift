import SwiftUI

struct TextsControl: View {
  let setting: TextsSetting
  @Environment(Pen.self) private var pen
  @State private var entries = Entries()

  var body: some View {
    VStack(spacing: Spacing.small) {
      ForEach(entries.list, content: removable)
      field(entries.blank)
    }
    .accessibilityElement(children: .contain)
    .accessibilityIdentifier(setting.id)
    .onChange(of: setting, initial: true) { entries.follow(setting) }
  }

  private var removable: (Entry) -> RemovableField {
    { entry in
      RemovableField(
        field: field(entry.draft),
        text: entry.place.text,
        remove: { entries.remove(entry, from: pen) }
      )
    }
  }

  private var field: (Draft) -> WrittenField {
    { draft in
      WrittenField(label: setting.label, placeholder: setting.placeholder, draft: draft)
    }
  }
}
