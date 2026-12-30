import SwiftUI

struct TextsControl: View {
  let setting: TextsSetting
  let say: Message.Say

  var body: some View {
    VStack(spacing: Spacing.small) {
      ForEach(Array(setting.texts.enumerated()), id: \.offset) { written($0, $1) }
      field(setting.texts.count, "")
    }
    .accessibilityElement(children: .contain)
    .accessibilityIdentifier(setting.id)
  }

  private var written: (Int, String) -> RemovableField {
    { place, text in RemovableField(field: field(place, text), remove: write(place)) }
  }

  private var write: (Int) -> (String) -> Void {
    { place in { say(setting.write($0, at: place)) } }
  }

  private var field: (Int, String) -> WrittenField {
    { place, text in
      WrittenField(
        label: setting.label,
        text: text,
        placeholder: setting.placeholder,
        write: write(place)
      )
    }
  }
}
