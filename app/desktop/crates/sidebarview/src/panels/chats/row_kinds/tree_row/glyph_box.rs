use gpui::{
    AnyElement, InteractiveElement, IntoElement, ParentElement, Styled, WeakEntity, div, px,
};
use sidebar::{Expansion, Row};
use ui::{Icon, Palette};

use crate::chrome::tone_color;
use crate::column::{SPACE_TILE, row_mark_view};
use crate::panels::chats::row_elements::RowGlyph;
use crate::panels::chats::row_kinds::tree_row::editable_mark;
use crate::sidebar::Sidebar;

const GLYPH: f32 = 16.0;

pub(super) fn glyph_box(
    (row, expansion): (&Row, Expansion),
    icon_editing: Option<WeakEntity<Sidebar>>,
    palette: &Palette,
) -> Option<AnyElement> {
    let glyph = RowGlyph::of(row, expansion)?;
    let frame = div()
        .debug_selector(|| "row-glyph".into())
        .flex()
        .flex_none()
        .items_center()
        .justify_center();
    let framed = match glyph {
        RowGlyph::Mark => {
            frame
                .size(px(SPACE_TILE))
                .children(header_mark(row, icon_editing, palette))
        },
        RowGlyph::Icon(name) => frame.size(px(GLYPH)).child(Icon::new(name).size(px(GLYPH))),
        RowGlyph::Lead(name, tone) => {
            let icon = Icon::new(name)
                .size(px(GLYPH))
                .color(tone_color(tone, palette));
            frame.size(px(GLYPH)).child(icon)
        },
    };
    Some(framed.into_any_element())
}

fn header_mark(
    row: &Row,
    icon_editing: Option<WeakEntity<Sidebar>>,
    palette: &Palette,
) -> Option<AnyElement> {
    let mark = row_mark_view(row.mark.as_ref()?, palette);
    let (Some(sidebar), Some(owner)) = (icon_editing, row.owner.clone()) else {
        return Some(mark);
    };
    Some(editable_mark::editable_mark(row, owner, mark, sidebar))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn a_repo_header_mark_is_18px(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::reference().with_git_owned_folder());
        let mark = cx.debug_bounds("repo-mark").unwrap_or_default();
        assert_eq!(mark.size, gpui::size(px(18.0), px(18.0)));
    }
}
