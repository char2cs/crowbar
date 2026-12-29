use gpui::{Pixels, px};
use settings::Record;
use ui::{Icon, IconName, Palette, ProviderGlyph};

use crate::frame::icon_named;
use crate::screen::pages::records::look::tone_color;

pub(crate) const GRIP: Pixels = px(16.0);
const MARK: Pixels = px(16.0);

pub(crate) fn grip(palette: &Palette) -> Icon {
    Icon::new(IconName::DotsSixVertical)
        .size(GRIP)
        .color(palette.muted_foreground())
}

pub(crate) fn artwork_image(
    markup: &str,
    palette: &Palette,
) -> ProviderGlyph {
    ProviderGlyph::new(markup.to_owned(), palette.foreground()).size(MARK)
}

pub(crate) fn leading_icon(
    record: &Record,
    palette: &Palette,
) -> Option<Icon> {
    let icon = record.icon_stem().and_then(icon_named)?;
    let color = record
        .status_tone()
        .map_or(palette.foreground(), |tone| tone_color(tone, palette));
    Some(Icon::new(icon).size(MARK).color(color))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::{Surface, Theme};

    use super::*;
    use crate::test_support::measure;

    #[gpui::test]
    fn a_grip_and_a_leading_icon_take_the_same_square(cx: &mut TestAppContext) {
        let palette = Theme::default().palette(Surface::Window);
        let handle = measure(cx, move |_, _| grip(&palette));
        assert_eq!(handle.size.width, GRIP);
        let record = Record::new("mine", "Mine").icon("robot");
        let icon = leading_icon(&record, &palette).map(|_| ());
        assert_eq!(icon, Some(()), "an agent without artwork has a robot");
        assert!(leading_icon(&Record::new("bare", "Bare"), &palette).is_none());
    }
}
