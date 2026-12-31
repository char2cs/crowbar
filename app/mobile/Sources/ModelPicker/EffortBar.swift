import SwiftUI

struct EffortBar: View {
  let levels: [Choice]
  let dial: EffortDial
  let lit: Int?
  let width: CGFloat
  @Environment(Look.self) private var look
  @Environment(\.accessibilityReduceMotion) private var stands

  var body: some View {
    ZStack(alignment: .leading) {
      Capsule()
        .fill(look.accent)
        .frame(width: width * dial.filled(through: lit))
        .animation(stands ? nil : .snappy(duration: Metric.snapDuration), value: lit)
      HStack(spacing: 0) { titles }
    }
    .frame(maxHeight: .infinity)
  }

  private var titles: some View {
    ForEach(Array(levels.enumerated()), id: \.element.id) { place, level in
      Text(level.title)
        .crowbarUI(.subheadline, weight: .medium)
        .foregroundStyle(place <= lit ?? -1 ? Color.white : look.text)
        .lineLimit(1)
        .minimumScaleFactor(Metric.labelShrink)
        .frame(maxWidth: .infinity)
    }
  }
}
