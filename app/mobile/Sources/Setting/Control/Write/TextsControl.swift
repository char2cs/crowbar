import SwiftUI

struct TextsControl: View {
  let setting: TextsSetting
  let say: Message.Say

  var body: some View {
    VStack(spacing: Spacing.small) {
      ForEach(Array(setting.texts.enumerated()), id: \.offset) { place, _ in removable(place) }
      field(setting.texts.count)
    }
    .accessibilityElement(children: .contain)
    .accessibilityIdentifier(setting.id)
  }

  private var removable: (Int) -> RemovableField {
    { place in
      RemovableField(field: field(place)) { say(setting.write("", at: place)) }
    }
  }

  private var field: (Int) -> WrittenField {
    { place in
      WrittenField(
        label: setting.label,
        placeholder: setting.placeholder,
        place: .texts(setting, place: place)
      )
    }
  }
}
