use gpui::{AnyElement, App, InteractiveElement as _, IntoElement, Window};
use settings::Block;

use crate::frame::Frame;
use crate::screen::pages::block::banner_block;
use crate::screen::pages::block::button_block;
use crate::screen::pages::block::empty_block;
use crate::screen::pages::block::page_note;
use crate::screen::pages::block::webview_block;
use crate::screen::pages::records::list_view;
use crate::screen::pages::section_view::section_view;
use crate::screen::pages::shortcuts::shortcuts_view;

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
        Block::Banner(banner) => {
            banner_block(frame, banner, window, cx).map(IntoElement::into_any_element)
        },
        Block::Webview(section) => {
            Some(webview_block(frame, section, window, cx).into_any_element())
        },
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::interaction::Intent;
    use crate::test_support::{inspect, open, run};
    use ui::TextInputEvent;

    fn visible_blocks(view: &crate::settings_view::SettingsView) -> usize {
        let count = view.state.page().map_or(0, |page| page.blocks().len());
        (0..count)
            .filter(|&index| view.state.block_visible(index))
            .count()
    }

    fn list_flags(view: &crate::settings_view::SettingsView) -> Option<Vec<bool>> {
        let page = view.state.page()?;
        let flags = page.blocks().iter();
        Some(
            flags
                .map(|block| matches!(block, settings::Block::List(_)))
                .collect(),
        )
    }

    #[gpui::test]
    fn the_extensions_page_lists_the_extensions_under_its_heading(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "extensions");
        assert!(cx.debug_bounds("page-heading").is_some());
        assert!(cx.debug_bounds("page-empty").is_none());
        let kinds = inspect(&harness, cx, list_flags);
        assert_eq!(kinds, Some(vec![false, false, true]));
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
