mod block;
pub(crate) mod records;
mod rows;
mod section_view;
pub(crate) mod shortcuts;
mod side;
mod tag;

use gpui::{
    AnyElement, App, Div, InteractiveElement as _, IntoElement, ParentElement, Pixels,
    ScrollHandle, Styled, Window, div, px,
};
use settings::{Block, Page};
use ui::{ScrollArea, Theme};

use crate::frame::Frame;
use crate::frame::PaneWidth;
use crate::frame::spacing;
use crate::screen::pages::block::{NOTE_FOOT, page_title, where_line, where_note};
use crate::screen::pages::block::{block_view, title_control};
use crate::screen::pages::side::{above, beside};

const TITLE_CLOSES: Pixels = px(14.0);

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
    let main = main_column(frame, page, (&mut *window, &mut *cx));
    let cards = page
        .cards()
        .map_or_default(|source| frame.records.cards(source));
    let theme = Theme::of(window, cx);
    let laid = match frame.width {
        PaneWidth::Broad => beside(main, &cards, &theme),
        PaneWidth::Wide | PaneWidth::Narrow => above(main, (&cards, frame.room), &theme),
    };
    div()
        .flex()
        .flex_col()
        .items_center()
        .pt(spacing::ROOMY)
        .px(frame.width.body_inset())
        .pb(frame.width.body_foot())
        .child(laid)
        .into_any_element()
}

fn main_column(
    frame: &Frame<'_>,
    page: &Page,
    (window, cx): (&mut Window, &mut App),
) -> Div {
    let selector = format!("settings-page-{}", page.id());
    let host = frame.state.engine_host().map(|host| host.name.as_str());
    let control = page
        .title_control()
        .and_then(|control| title_control(frame, control));
    let place = where_line(page, host)
        .map(|text| where_note(&text, window, cx).debug_selector(|| "page-note".to_owned()));
    div()
        .debug_selector(move || selector)
        .flex()
        .flex_col()
        .child(page_title(page.label(), control, window, cx))
        .children(place)
        .child(blocks(frame, page.blocks(), (window, cx)))
}

fn blocks(
    frame: &Frame<'_>,
    blocks: &[Block],
    (window, cx): (&mut Window, &mut App),
) -> Div {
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

fn is_titled(block: &Block) -> bool {
    match block {
        Block::Section(section) => section.show_header(),
        Block::List(list) => list.title().is_some(),
        Block::Shortcuts(_) => true,
        _ => false,
    }
}

fn gap(
    previous: Option<&Block>,
    block: &Block,
) -> Pixels {
    let spaces_itself = is_titled(block) || matches!(block, Block::Empty(_));
    match (previous, block) {
        (None, _) if spaces_itself => -TITLE_CLOSES,
        (Some(Block::Heading(_)), _) if spaces_itself => -NOTE_FOOT,
        (None | Some(Block::Heading(_)), _)
        | (Some(Block::Section(_) | Block::List(_)), Block::Section(_)) => px(0.0),
        _ if is_titled(block) => px(0.0),
        (Some(Block::Banner(_)), _) => spacing::ROOMY,
        _ => spacing::GENEROUS,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::interaction::Intent;
    use crate::test_support::{Harness, backend, inspect, open, open_with, run};
    use settings::{Block, Card, CardSource, Page, PageId, default_schema};
    use ui::TextInputEvent;

    #[gpui::test]
    fn the_column_is_at_most_640_wide_and_centred_with_the_side_it_leaves_room_for(
        cx: &mut TestAppContext
    ) {
        const CASES: &[(f32, f32, f32)] = &[
            (1200.0, 208.0 + 24.0 + 28.0, 640.0),
            (1040.0, 208.0 + 24.0, 784.0 - 220.0 - 28.0),
            (1000.0, 208.0 + 24.0 + 52.0, 640.0),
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

    fn title_lefts(
        harness: &Harness,
        cx: &mut gpui::VisualTestContext,
    ) -> Vec<gpui::Pixels> {
        let pages = page_ids(harness, cx);
        let left_on = |page: PageId| {
            run(harness, Intent::Select(page), cx);
            cx.debug_bounds("page-title").unwrap().left()
        };
        pages.into_iter().map(left_on).collect()
    }

    #[gpui::test]
    fn the_title_keeps_its_place_between_pages_with_and_without_cards(cx: &mut TestAppContext) {
        let backend = backend().with_cards(CardSource::Agents, vec![Card::new("Descriptors")]);
        let (harness, cx) = open_with(cx, "general", backend);
        for pane in [1400.0, 1040.0, 900.0, 500.0] {
            cx.simulate_resize(gpui::size(gpui::px(pane), gpui::px(900.0)));
            let mut lefts = title_lefts(&harness, cx);
            lefts.dedup();
            assert_eq!(lefts.len(), 1, "{pane}: {lefts:?}");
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
        let heading = cx.debug_bounds("page-heading").unwrap();
        assert_eq!(f32::from(heading.top() - note.bottom()), 10.0);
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
        let targets: Vec<String> = controls
            .chain(block_targets())
            .chain(["page-control".to_owned()])
            .collect();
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
