use gpui::{AnyElement, App, InteractiveElement as _, IntoElement, Window};
use settings::Block;

use crate::frame::Frame;
use crate::screen::pages::button_block::button_block;
use crate::screen::pages::empty_block::empty_block;
use crate::screen::pages::records::list_view;
use crate::screen::pages::section_view::section_view;
use crate::screen::pages::shortcuts::shortcuts_view;
use crate::screen::pages::title_block::page_note;

pub(crate) fn block_view(
    frame: &Frame<'_>,
    entry: (usize, &Block),
    (window, cx): (&mut Window, &mut App),
) -> Option<AnyElement> {
    let (index, block) = entry;
    match block {
        Block::Section(section) => section_view(frame, section, (window, cx)),
        _ if !frame.state.block_visible(index) => None,
        Block::Shortcuts(group) => Some(shortcuts_view(frame, group, (window, cx))),
        Block::Heading(heading) => Some(
            page_note(heading.description(), window, cx)
                .debug_selector(|| "page-heading".to_owned())
                .into_any_element(),
        ),
        Block::List(list) => Some(list_view(frame, list, (window, cx)).into_any_element()),
        Block::Button(spec) => {
            button_block(frame, spec, window, cx).map(IntoElement::into_any_element)
        },
        Block::Empty(notice) => {
            Some(empty_block(notice, frame.width, window, cx).into_any_element())
        },
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::intent::Intent;
    use crate::test_support::{inspect, open, run};
    use ui::TextInputEvent;

    fn visible_blocks(view: &crate::settings_view::SettingsView) -> usize {
        let count = view.state.page().map_or(0, |page| page.blocks().len());
        (0..count)
            .filter(|&index| view.state.block_visible(index))
            .count()
    }

    #[gpui::test]
    fn the_extensions_page_says_there_are_none_under_its_heading(cx: &mut TestAppContext) {
        let (_harness, cx) = open(cx, "extensions");
        let heading = cx.debug_bounds("page-heading").expect("the heading");
        let notice = cx.debug_bounds("page-empty").expect("the notice");
        assert_eq!(f32::from(notice.top() - heading.bottom()), 24.0);
        assert_eq!(notice.size.width, heading.size.width);
        assert!(f32::from(notice.size.height) > 2.0 * 44.0 + 28.0 + 10.0);
    }

    #[gpui::test]
    fn the_agent_lists_show_with_the_permission_row_and_hide_without_it(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let mut shown = |query: &str| {
            let typed = Intent::Search(TextInputEvent::Changed(query.to_owned()));
            run(&harness, typed, cx);
            inspect(&harness, cx, visible_blocks)
        };
        assert_eq!(shown("permission"), 4, "heading, upload and both lists");
        assert_eq!(shown("chat by default"), 0);
    }
}
