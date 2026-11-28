use gpui::{
    AnyElement, Div, InteractiveElement, IntoElement, ParentElement, SharedString, Styled,
    WeakEntity, div, px,
};
use sidebar::{Expansion, Row};
use ui::{FlickerSpinner, Icon, Palette};

use crate::column::{SPACE_TILE, repo_mark_view};
use crate::panels::chats::kinds::tree_row::editable_mark;
use crate::panels::chats::parts::RowGlyph;
use crate::sidebar::Sidebar;

const GLYPH: f32 = 16.0;

pub(super) fn glyph_box(
    (row, expansion): (&Row, Expansion),
    icon_editing: Option<WeakEntity<Sidebar>>,
    palette: &Palette,
) -> AnyElement {
    let frame = div().flex().flex_none().items_center().justify_center();
    match RowGlyph::of(row, expansion) {
        RowGlyph::Spinner => frame
            .size(px(GLYPH))
            .child(spinner(row, palette))
            .into_any_element(),
        RowGlyph::Mark => frame
            .size(px(SPACE_TILE))
            .children(header_mark(row, icon_editing, palette))
            .into_any_element(),
        RowGlyph::Icon(name, weight, tone) => {
            let icon = Icon::new(name).weight(weight).size(px(GLYPH));
            let icon = match tone.color() {
                Some(color) => icon.color(color),
                None => icon,
            };
            frame.size(px(GLYPH)).child(icon).into_any_element()
        },
    }
}

fn spinner(
    row: &Row,
    palette: &Palette,
) -> Div {
    let id = SharedString::from(format!("spin-{}", row.id.as_str()));
    let spinner = FlickerSpinner::new(id)
        .size(px(GLYPH))
        .color(palette.foreground());
    div().debug_selector(|| "row-spinner".into()).child(spinner)
}

fn header_mark(
    row: &Row,
    icon_editing: Option<WeakEntity<Sidebar>>,
    palette: &Palette,
) -> Option<AnyElement> {
    let mark = repo_mark_view(row.mark.as_ref()?, palette);
    let Some(sidebar) = icon_editing else {
        return Some(mark);
    };
    Some(editable_mark::editable_mark(
        row,
        (mark, px(SPACE_TILE)),
        sidebar,
    ))
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use sidebar::Activity;
    use ui::{Surface, Theme};

    use super::*;
    use crate::test_support::prelude::*;
    use crate::test_support::{chat, mount};

    #[gpui::test]
    fn a_repo_header_mark_is_18px(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::reference());
        let mark = cx.debug_bounds("repo-mark").unwrap_or_default();
        assert_eq!(mark.size, gpui::size(px(18.0), px(18.0)));
    }

    #[gpui::test]
    fn a_working_rows_spinner_is_16px(cx: &mut TestAppContext) {
        let mut row = chat("Refactor");
        row.activity = Activity::Working;
        let row = Rc::new(row);
        let cx = mount(cx, move |_, cx| {
            let palette = &Theme::of(cx).palette(Surface::Chrome);
            glyph_box((&row, Expansion::Expanded), None, palette)
        });
        let spinner = cx.debug_bounds("row-spinner").unwrap_or_default();
        assert_eq!(spinner.size, gpui::size(px(16.0), px(16.0)));
    }
}
