use gpui::{
    App, Div, FontWeight, InteractiveElement as _, ParentElement as _, Pixels, Styled as _, Window,
    div, px,
};
use settings::EmptyNotice;
use ui::text_size;
use ui::{Icon, Surface, Theme};

use crate::frame::PaneWidth;
use crate::frame::icon_named;

const TOP: Pixels = px(24.0);
const SIDE: Pixels = px(20.0);
const NARROW_SIDE: Pixels = px(4.0);
const ENDS: Pixels = px(44.0);
const GAP: Pixels = px(10.0);
const CORNER: Pixels = px(14.0);
const ICON: Pixels = px(28.0);
const TEXT: gpui::Rems = text_size::of(13.0);

pub(crate) fn empty_block(
    notice: &EmptyNotice,
    width: PaneWidth,
    window: &Window,
    cx: &App,
) -> Div {
    let side = match width {
        PaneWidth::Broad | PaneWidth::Wide => SIDE,
        PaneWidth::Narrow => NARROW_SIDE,
    };
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Window);
    let muted = palette.muted_foreground();
    let icon = icon_named(notice.icon()).map(|icon| Icon::new(icon).size(ICON).color(muted));
    div()
        .flex()
        .flex_col()
        .items_center()
        .gap(GAP)
        .mt(TOP)
        .px(side)
        .py(ENDS)
        .rounded(CORNER)
        .border_1()
        .border_dashed()
        .border_color(palette.border())
        .font_family(theme.ui_family())
        .text_size(TEXT)
        .font_weight(FontWeight::MEDIUM)
        .text_color(muted)
        .debug_selector(|| "page-empty".into())
        .children(icon)
        .child(notice.title().to_owned())
}

#[cfg(test)]
mod tests {
    use gpui::{IntoElement as _, TestAppContext};
    use settings::{Block, ExtensionSpec, schema_with_extensions};

    use super::*;
    use crate::test_support::measure;

    #[gpui::test]
    fn the_icon_and_title_sit_inside_the_padded_border(cx: &mut TestAppContext) {
        let schema = schema_with_extensions(&[ExtensionSpec::new("bare", "Bare")]).unwrap();
        let notice = schema
            .pages()
            .iter()
            .flat_map(|page| page.blocks().iter())
            .find_map(|block| match block {
                Block::Empty(notice) => Some(notice.clone()),
                _ => None,
            })
            .unwrap();
        let bounds = measure(cx, move |window, cx| {
            empty_block(&notice, PaneWidth::Wide, window, cx).into_any_element()
        });
        assert!(bounds.size.height > ENDS + ENDS + ICON + GAP);
    }
}
