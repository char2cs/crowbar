mod banner_block;
mod block_view;
mod button_block;
mod empty_block;
pub(crate) mod records;
mod rows;
mod section_view;
pub(crate) mod shortcuts;
mod title_block;
mod webview_block;

use gpui::{
    AnyElement, App, InteractiveElement as _, IntoElement, ParentElement, Pixels, ScrollHandle,
    Styled, Window, div, px,
};
use settings::{Block, Page};
use ui::ScrollArea;

use crate::frame::Frame;
use crate::frame::spacing;
use crate::screen::pages::block_view::block_view;
use crate::screen::pages::title_block::{NOTE_FOOT, page_note, page_title, where_line};

const COLUMN: Pixels = px(640.0);

pub(crate) fn content(
    frame: &Frame<'_>,
    scroll: &ScrollHandle,
    (window, cx): (&mut Window, &mut App),
) -> impl IntoElement {
    let inner = match frame.state.page() {
        Some(page) => body_of(frame, page, (window, cx)),
        None => div().into_any_element(),
    };
    div()
        .flex_1()
        .min_w_0()
        .h_full()
        .child(ScrollArea::new("settings-page", scroll, inner))
}

fn body_of(
    frame: &Frame<'_>,
    page: &Page,
    (window, cx): (&mut Window, &mut App),
) -> AnyElement {
    let selector = format!("settings-page-{}", page.id());
    let host = frame.state.engine_host().map(|host| host.name.as_str());
    let column = div()
        .debug_selector(move || selector)
        .w_full()
        .max_w(COLUMN)
        .flex()
        .flex_col()
        .child(page_title(page.label(), cx))
        .children(
            where_line(page, host)
                .map(|text| page_note(&text, cx).debug_selector(|| "page-note".to_owned())),
        )
        .child(blocks(frame, page.blocks(), (window, cx)));
    div()
        .flex()
        .flex_col()
        .items_center()
        .pt(spacing::ROOMY)
        .px(frame.width.body_inset())
        .pb(frame.width.body_foot())
        .child(column)
        .into_any_element()
}

fn blocks(
    frame: &Frame<'_>,
    blocks: &[Block],
    (window, cx): (&mut Window, &mut App),
) -> gpui::Div {
    let drawn: Vec<(&Block, AnyElement)> = blocks
        .iter()
        .enumerate()
        .filter_map(|(index, block)| {
            let view = block_view(frame, (index, block), (&mut *window, &mut *cx));
            view.map(|view| (block, view))
        })
        .collect();
    let above: Vec<Option<&Block>> = std::iter::once(None)
        .chain(drawn.iter().map(|(block, _)| Some(*block)))
        .collect();
    let spaced = drawn
        .into_iter()
        .zip(above)
        .map(|((block, view), previous)| div().mt(gap(previous, block)).child(view));
    div().flex().flex_col().children(spaced)
}

fn gap(
    previous: Option<&Block>,
    block: &Block,
) -> Pixels {
    let titled = match block {
        Block::Section(section) => section.show_header(),
        Block::Shortcuts(_) => true,
        _ => false,
    };
    match (previous, block) {
        (None | Some(Block::Heading(_)), Block::Empty(_)) => -NOTE_FOOT,
        (None | Some(Block::Heading(_)), _) if titled => -NOTE_FOOT,
        (None | Some(Block::Heading(_)), _) | (Some(Block::Section(_)), Block::Section(_)) => {
            px(0.0)
        },
        _ if titled => px(0.0),
        _ => spacing::GENEROUS,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::intent::Intent;
    use crate::test_support::{Harness, inspect, open, run};
    use settings::{Block, Page, PageId, default_schema};
    use ui::TextInputEvent;

    #[gpui::test]
    fn the_column_is_at_most_640_wide_and_centred_beside_the_rail(cx: &mut TestAppContext) {
        const CASES: &[(f32, f32, f32)] = &[
            (1200.0, 208.0 + 176.0, 640.0),
            (700.0, 208.0 + 24.0, 444.0),
            (500.0, 52.0 + 14.0, 420.0),
        ];
        let (_harness, cx) = open(cx, "appearance");
        for &(pane, left, width) in CASES {
            cx.simulate_resize(gpui::size(gpui::px(pane), gpui::px(900.0)));
            cx.run_until_parked();
            let column = cx.debug_bounds("settings-page-appearance").unwrap();
            let placed = (f32::from(column.left()), f32::from(column.size.width));
            assert_eq!(placed, (left, width), "{pane}");
        }
    }

    #[gpui::test]
    fn a_client_page_has_no_note_between_its_title_and_first_section(cx: &mut TestAppContext) {
        let (_harness, cx) = open(cx, "appearance");
        let title = cx.debug_bounds("page-title").unwrap();
        let section = cx.debug_bounds("section-title-Icons").unwrap();
        assert_eq!(cx.debug_bounds("page-note"), None);
        assert_eq!(f32::from(title.size.height), 36.0);
        assert_eq!(f32::from(title.top()), 12.0 + 4.0);
        assert_eq!(
            f32::from(section.top() - title.bottom()),
            12.0 - 14.0 + 22.0
        );
    }

    #[gpui::test]
    fn an_engine_page_s_note_sits_4px_under_its_title(cx: &mut TestAppContext) {
        let (_harness, cx) = open(cx, "providers");
        let title = cx.debug_bounds("page-title").unwrap();
        let note = cx.debug_bounds("page-note").unwrap();
        assert_eq!(f32::from(note.top() - title.bottom()), 4.0);
    }

    #[gpui::test]
    fn a_search_with_no_match_leaves_no_page_to_show(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        run(
            &harness,
            Intent::Search(TextInputEvent::Changed("zzzz".to_owned())),
            cx,
        );
        assert!(inspect(&harness, cx, |view| view
            .state
            .visible_pages()
            .is_empty()));
    }

    #[gpui::test]
    fn another_page_keeps_the_scroll_offset_of_the_one_scroller(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "editor");
        cx.simulate_resize(gpui::size(gpui::px(900.0), gpui::px(400.0)));
        cx.run_until_parked();
        let top = |cx: &mut gpui::VisualTestContext| {
            cx.debug_bounds("row-text-fontFamily")
                .map(|bounds| bounds.top())
        };
        let fresh = top(cx);
        run(&harness, Intent::Select(PageId::from("keybindings")), cx);
        let chord = cx.debug_bounds("chord-navigation.toggleConsole").unwrap();
        cx.simulate_event(gpui::ScrollEvent {
            position: chord.center(),
            delta: gpui::ScrollDelta::Pixels(gpui::point(gpui::px(0.0), gpui::px(-400.0))),
            ..Default::default()
        });
        cx.run_until_parked();
        run(&harness, Intent::Select(PageId::from("editor")), cx);
        let moved = top(cx);
        assert!(
            moved.zip(fresh).is_some_and(|(moved, fresh)| moved < fresh),
            "{moved:?} above {fresh:?}"
        );
    }

    const NARROWEST_PANE: f32 = 160.0;
    const TEXT_FLOOR: f32 = 70.0;
    const TITLE_LINE: f32 = 36.0;

    fn bounds_of(
        cx: &mut gpui::VisualTestContext,
        selector: &str,
    ) -> Option<gpui::Bounds<gpui::Pixels>> {
        cx.debug_bounds(Box::leak(selector.to_owned().into_boxed_str()))
    }

    fn narrowest(cx: &mut TestAppContext) -> (Harness, &mut gpui::VisualTestContext) {
        let (harness, cx) = open(cx, "general");
        cx.simulate_resize(gpui::size(gpui::px(NARROWEST_PANE), gpui::px(900.0)));
        (harness, cx)
    }

    fn page_ids(
        harness: &Harness,
        cx: &mut gpui::VisualTestContext,
    ) -> Vec<PageId> {
        inspect(harness, cx, |view| {
            let pages = view.state.visible_pages();
            pages.iter().map(|page| page.id().clone()).collect()
        })
    }

    fn row_keys() -> Vec<String> {
        let schema = default_schema().unwrap();
        schema
            .rows()
            .map(|row| row.key().as_str().to_owned())
            .collect()
    }

    fn block_targets() -> Vec<String> {
        let schema = default_schema().unwrap();
        let blocks = schema.pages().iter().flat_map(Page::blocks);
        blocks
            .flat_map(|block| match block {
                Block::Button(spec) => vec![format!("button-{}", spec.label())],
                Block::Shortcuts(group) => group
                    .shortcuts()
                    .iter()
                    .map(|shortcut| format!("chord-{}", shortcut.command()))
                    .collect(),
                _ => Vec::new(),
            })
            .collect()
    }

    fn squeezed(
        cx: &mut gpui::VisualTestContext,
        key: &str,
    ) -> Option<String> {
        let row = bounds_of(cx, &format!("row-{key}"))?;
        let control = bounds_of(cx, &format!("row-control-{key}"))?;
        let text = bounds_of(cx, &format!("row-text-{key}"))?;
        let held = control.right() <= row.right() && text.size.width >= gpui::px(TEXT_FLOOR);
        (!held).then(|| format!("{key}: row {row:?} text {text:?} control {control:?}"))
    }

    fn past_the_column(
        cx: &mut gpui::VisualTestContext,
        selector: &str,
    ) -> Option<String> {
        let edge = cx.debug_bounds("page-title")?.right();
        let target = bounds_of(cx, selector)?;
        (target.right() > edge).then(|| format!("{selector}: {target:?} past {edge:?}"))
    }

    #[gpui::test]
    fn no_page_title_breaks_in_the_narrowest_pane(cx: &mut TestAppContext) {
        let (harness, cx) = narrowest(cx);
        for page in page_ids(&harness, cx) {
            run(&harness, Intent::Select(page.clone()), cx);
            let title = cx.debug_bounds("page-title").unwrap();
            assert!(
                title.size.height <= gpui::px(TITLE_LINE),
                "{page} {title:?}"
            );
        }
    }

    #[gpui::test]
    fn every_row_of_every_page_fits_the_narrowest_pane(cx: &mut TestAppContext) {
        let (harness, cx) = narrowest(cx);
        let keys = row_keys();
        let mut faults = Vec::new();
        for page in page_ids(&harness, cx) {
            run(&harness, Intent::Select(page), cx);
            faults.extend(keys.iter().filter_map(|key| squeezed(cx, key)));
        }
        assert!(faults.is_empty(), "{}", faults.join("\n"));
    }

    #[gpui::test]
    fn no_control_chord_or_button_passes_the_narrowest_column(cx: &mut TestAppContext) {
        let (harness, cx) = narrowest(cx);
        let controls = row_keys()
            .into_iter()
            .flat_map(|key| [format!("row-select-{key}"), format!("number-field-{key}")]);
        let targets: Vec<String> = controls.chain(block_targets()).collect();
        let mut faults = Vec::new();
        for page in page_ids(&harness, cx) {
            run(&harness, Intent::Select(page), cx);
            faults.extend(
                targets
                    .iter()
                    .filter_map(|target| past_the_column(cx, target)),
            );
        }
        assert!(faults.is_empty(), "{}", faults.join("\n"));
    }
}
