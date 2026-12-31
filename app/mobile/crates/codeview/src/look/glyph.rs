use gpui::{AnyElement, Hsla, IntoElement as _, Pixels, SharedString};
use ideshell::{FileGlyph, TabLook};
use ui::{Icon, IconName, ProviderGlyph};

pub(crate) fn of_tab(
    look: &TabLook,
    size: Pixels,
    ink: Hsla,
) -> AnyElement {
    match &look.artwork {
        Some(svg) => artwork(svg.clone(), size, ink),
        None => icon(look.icon, size, ink),
    }
}

pub(crate) fn of_file(
    glyph: FileGlyph,
    size: Pixels,
    ink: Hsla,
) -> AnyElement {
    match glyph {
        FileGlyph::Phosphor(name) => icon(name, size, ink),
        FileGlyph::Monochrome(svg) => artwork(svg, size, ink),
        FileGlyph::Colored(svg) => artwork(svg, size, ink),
    }
}

fn icon(
    name: IconName,
    size: Pixels,
    ink: Hsla,
) -> AnyElement {
    Icon::new(name).size(size).color(ink).into_any_element()
}

fn artwork(
    svg: impl Into<SharedString>,
    size: Pixels,
    ink: Hsla,
) -> AnyElement {
    ProviderGlyph::new(svg, ink).size(size).into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::{AvailableSpace, Size, TestAppContext, VisualTestContext, px, size};
    use sidebar::{FileKind, IconTheme};
    use ui::MaterialTable;

    use super::*;

    const PICTURE: f32 = 20.0;

    fn measured(
        mut glyph: AnyElement,
        cx: &mut VisualTestContext,
    ) -> Size<Pixels> {
        let room = AvailableSpace::min_size();
        let mut measured = Size::default();
        cx.draw(gpui::Point::default(), room, |window, cx| {
            measured = glyph.layout_as_root(room, window, cx);
            gpui::div()
        });
        measured
    }

    #[gpui::test]
    fn every_kind_of_picture_is_drawn_in_its_size(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let cx = cx.add_empty_window();
        for theme in [
            IconTheme::Classic,
            IconTheme::Material,
            IconTheme::ColorfulMaterial,
        ] {
            let icons = MaterialTable::default();
            let picture = FileGlyph::of((theme, FileKind::File), "a.rs", &icons);
            let glyph = of_file(picture, px(PICTURE), gpui::black());
            let measured = measured(glyph, cx);
            assert_eq!(measured, size(px(PICTURE), px(PICTURE)), "{theme:?}");
        }
    }
}
