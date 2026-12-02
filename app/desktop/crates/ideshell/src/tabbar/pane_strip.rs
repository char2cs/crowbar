use gpui::{
    App, Entity, InteractiveElement, IntoElement, ParentElement, RenderOnce, ScrollHandle,
    SharedString, StatefulInteractiveElement, Styled, Window, canvas, div, px,
};
use protocol::PaneId;
use ui::{IconName, MenuAction, MenuItem, Palette, Placement, Surface, Theme};

use crate::tabbar::drag::carried_tab::CarriedTab;
use crate::tabbar::drag::strip_pointer;
use crate::tabbar::overflow_entry::OverflowEntry;
use crate::tabbar::review_button::review_button;
use crate::tabbar::strip_state::StripState;
use crate::tabbar::strip_state::input_mode::InputMode;
use crate::tabbar::tab::strip_tab::StripTab;
use crate::tabbar::tab::tab_state::TabState;
use crate::tabbar::tab_actions::{StripKeys, TabAction, TabMove, TabOverflow};
use crate::toprow::row_button::{RowButton, SIZE as BUTTON_SIZE};

pub const STRIP_HEIGHT: f32 = 42.0;
const PAD_X: f32 = 6.0;
const GAP: f32 = 3.0;
const MORE_GLYPH: f32 = 14.0;

type Shown = (PaneId, usize);

#[derive(IntoElement)]
pub struct PaneStrip {
    pub key: PaneId,
    pub scroll: ScrollHandle,
    pub split: TabAction,
    pub close: TabAction,
    pub tabs: Vec<StripTab>,
    pub shown: Option<usize>,
    pub reorder: TabMove,
    pub add: TabAction,
    pub keys: StripKeys,
    pub overflow: TabOverflow,
    pub review: Option<TabAction>,
}

impl RenderOnce for PaneStrip {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = &Theme::of(cx).palette(Surface::Window);
        let name = self.key.as_str();
        let state = window.use_keyed_state(id_of(name, "state"), cx, |_, cx| StripState::new(cx));
        let shown = shown_of(&self);
        state.update(cx, |state, _| state.scroll = self.scroll);
        let (focus, scroll, overflowing) = {
            let held = state.read(cx);
            (held.focus.clone(), held.scroll.clone(), held.overflowing)
        };
        let mode = StripState::shown_mode(&state, &focus, (window, cx));
        let keys = self.keys;
        let (measuring, typing, pressing) = (state.clone(), state.clone(), state.clone());
        let landing = strip_pointer::probe(state.clone(), self.reorder);
        let spacer = self.tabs.is_empty().then(|| div().flex_1());
        let tabs = (!self.tabs.is_empty()).then(|| {
            scroller(name, &scroll)
                .children(CarriedTab::seated(ringing(self.tabs, mode), &state, cx))
                .child(add_button(name, self.add))
        });
        let more = overflowing.then(|| more_tabs(name, self.overflow, palette));
        row(name, palette)
            .track_focus(&focus)
            .on_key_down(move |event, window, cx| {
                StripState::use_mode(&typing, InputMode::Keyboard, cx);
                keys(event.keystroke.key.as_str(), window, cx);
            })
            .capture_any_mouse_down(move |_, window, cx| {
                StripState::use_mode(&pressing, InputMode::Pointer, cx);
                window.focus(&focus, cx);
            })
            .children(tabs)
            .children(spacer)
            .child(probe(&scroll, (measuring, shown)))
            .child(landing)
            .children(more)
            .children(self.review.map(|review| review_button(name, review)))
            .children(shell_buttons(name, (self.split, self.close)))
    }
}

fn row(
    name: &str,
    palette: &Palette,
) -> gpui::Stateful<gpui::Div> {
    div()
        .id(id_of(name, "row"))
        .debug_selector(|| "pane-strip-row".into())
        .flex()
        .items_center()
        .gap(px(GAP))
        .px(px(PAD_X))
        .border_b_1()
        .border_color(palette.border())
        .w_full()
        .h(px(STRIP_HEIGHT))
        .overflow_hidden()
}

fn ringing(
    tabs: Vec<StripTab>,
    mode: InputMode,
) -> Vec<StripTab> {
    tabs.into_iter()
        .map(|tab| StripTab {
            ringed: mode.rings() && tab.state == TabState::Active,
            ..tab
        })
        .collect()
}

fn scroller(
    name: &str,
    scroll: &ScrollHandle,
) -> gpui::Stateful<gpui::Div> {
    div()
        .id(id_of(name, "tabs"))
        .flex()
        .flex_1()
        .min_w_0()
        .items_center()
        .gap(px(GAP))
        .overflow_x_scroll()
        .track_scroll(scroll)
}
fn shown_of(strip: &PaneStrip) -> Option<Shown> {
    let shown = strip.shown?;
    let tab = strip.tabs.get(shown)?;
    Some((tab.pane.clone(), shown))
}

fn id_of(
    name: &str,
    part: &str,
) -> gpui::ElementId {
    SharedString::from(format!("pane-strip-{part}-{name}")).into()
}
fn probe(
    scroll: &ScrollHandle,
    (state, shown): (Entity<StripState>, Option<Shown>),
) -> impl IntoElement {
    let scroll = scroll.clone();
    canvas(
        move |_, _, cx: &mut App| remeasure(&state, (&scroll, shown.as_ref()), cx),
        |_, (), _, _| {},
    )
    .absolute()
    .size_0()
}

fn remeasure(
    state: &Entity<StripState>,
    (scroll, shown): (&ScrollHandle, Option<&Shown>),
    cx: &mut App,
) {
    let (spill, width) = (scroll.max_offset().x, scroll.bounds().size.width);
    let changed = state.update(cx, |state, _| {
        let resized = state.measure(spill);
        let followed = shown.is_some_and(|(pane, item)| state.follow(pane, *item, width));
        resized | followed
    });
    if !changed {
        return;
    }
    let state = state.clone();
    cx.defer(move |cx| state.update(cx, |_, cx| cx.notify()));
}

fn add_button(
    name: &str,
    on_add: TabAction,
) -> RowButton {
    RowButton {
        id: format!("add-{name}").into(),
        icon: IconName::Plus,
        tip: "New IDE tab".into(),
        on_click: on_add,
    }
}

fn shell_buttons(
    name: &str,
    (split, close): (TabAction, TabAction),
) -> [RowButton; 2] {
    [
        RowButton {
            id: format!("split-{name}").into(),
            icon: IconName::SquareSplitHorizontal,
            tip: "Split with chat".into(),
            on_click: split,
        },
        RowButton {
            id: format!("close-ide-{name}").into(),
            icon: IconName::X,
            tip: "Close IDE shell".into(),
            on_click: close,
        },
    ]
}

fn more_tabs(
    name: &str,
    entries: TabOverflow,
    palette: &Palette,
) -> impl IntoElement {
    let trigger = div()
        .size(px(BUTTON_SIZE))
        .flex()
        .items_center()
        .justify_center()
        .rounded(ui::radius::MD)
        .text_color(palette.muted_foreground())
        .hover(|trigger| trigger.bg(palette.accent()))
        .debug_selector(|| "strip-more".into())
        .child(ui::Icon::new(IconName::CaretDown).size(px(MORE_GLYPH)));
    div().flex_none().child(
        ui::DropdownMenu::lazy(id_of(name, "more"), trigger, move |cx| {
            entries(cx).into_iter().map(row_of).collect()
        })
        .placement(Placement::BelowEnd),
    )
}

fn row_of(entry: OverflowEntry) -> MenuItem {
    let select = entry.select;
    let action = MenuAction::new(entry.label, move |window, cx| select(window, cx));
    MenuItem::Action(match entry.state {
        TabState::Active => action.checked(),
        TabState::Idle => action,
    })
}

ui::opaque_debug!(PaneStrip);

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{
        Context, IntoElement, Modifiers, ParentElement, Render, Styled, TestAppContext, Window,
        div, px,
    };
    use ui::{Motion, Theme};

    use super::*;
    use crate::tabbar::look::tab_look::TabLook;
    use crate::tabbar::tab::tab_end::TabEnd;
    use crate::tabbar::tab_actions::{TabActions, TabMenu, TabMove};

    fn loose_tab(name: &str) -> StripTab {
        let nothing: TabAction = Rc::new(|_, _| {});
        let actions = TabActions {
            select: Rc::clone(&nothing),
            close: Rc::clone(&nothing),
            remove: nothing,
            keep: None,
        };
        StripTab {
            pane: PaneId::new(name).expect("valid"),
            look: TabLook::plain(format!("A rather long tab title {name}")),
            state: TabState::Idle,
            end: TabEnd::Close,
            menu: Rc::new(|_| Rc::from(Vec::new())),
            actions,
            ringed: false,
        }
    }

    fn entry_named(name: &str) -> OverflowEntry {
        OverflowEntry {
            label: name.to_owned().into(),
            state: TabState::Idle,
            select: Rc::new(|_, _| {}),
        }
    }

    type Moves = Rc<std::cell::RefCell<Vec<(String, usize)>>>;

    const CHOSEN: usize = usize::MAX;

    fn chosen(
        tab: StripTab,
        moves: &Moves,
    ) -> StripTab {
        let (moves, name) = (Rc::clone(moves), tab.pane.as_str().to_owned());
        let select: TabAction =
            Rc::new(move |_, _| moves.borrow_mut().push((name.clone(), CHOSEN)));
        let TabActions {
            close,
            remove,
            keep,
            ..
        } = tab.actions;
        let actions = TabActions {
            select,
            close,
            remove,
            keep,
        };
        StripTab { actions, ..tab }
    }

    fn strip_of(
        tabs: usize,
        shown: usize,
        (scroll, moves, asked): (&ScrollHandle, &Moves, &Asked),
    ) -> PaneStrip {
        let nothing: TabAction = Rc::new(|_, _| {});
        let moved = Rc::clone(moves);
        let reorder: TabMove = Rc::new(move |pane, index, _, _| {
            moved.borrow_mut().push((pane.as_str().to_owned(), index));
        });
        let names: Vec<String> = (0..tabs).map(|index| format!("t{index}")).collect();
        let listed = names.clone();
        let (menus, entries) = (Rc::clone(&asked.menus), Rc::clone(&asked.entries));
        PaneStrip {
            key: PaneId::new("t0").expect("valid"),
            scroll: scroll.clone(),
            split: Rc::clone(&nothing),
            close: Rc::clone(&nothing),
            tabs: names
                .iter()
                .map(|name| chosen(loose_tab(name), moves))
                .map(|tab| StripTab {
                    menu: asking(&menus),
                    ..tab
                })
                .collect(),
            shown: Some(shown),
            reorder,
            add: nothing,
            keys: Rc::new(|_, _, _| {}),
            overflow: Rc::new(move |_| {
                entries.set(entries.get() + 1);
                listed.iter().map(|name| entry_named(name)).collect()
            }),
            review: Some(Rc::new(|_, _| {})),
        }
    }

    #[derive(Default)]
    struct Asked {
        menus: Rc<Cell<usize>>,
        entries: Rc<Cell<usize>>,
    }

    fn close_row() -> MenuItem {
        MenuItem::Action(MenuAction::new("Close", |_, _| {}))
    }

    fn asking(menus: &Rc<Cell<usize>>) -> TabMenu {
        let menus = Rc::clone(menus);
        Rc::new(move |_| {
            menus.set(menus.get() + 1);
            Rc::from(vec![close_row()])
        })
    }

    struct Narrow {
        tabs: usize,
        shown: usize,
        width: f32,
        moves: Moves,
        asked: Asked,
        scroll: ScrollHandle,
    }

    impl Render for Narrow {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let held = (&self.scroll, &self.moves, &self.asked);
            div()
                .w(px(self.width))
                .child(strip_of(self.tabs, self.shown, held))
        }
    }

    fn opened(
        cx: &mut TestAppContext,
        (tabs, width): (usize, f32),
    ) -> &mut gpui::VisualTestContext {
        opened_showing(cx, (tabs, 0, width))
    }

    fn opened_showing(
        cx: &mut TestAppContext,
        shape: (usize, usize, f32),
    ) -> &mut gpui::VisualTestContext {
        opened_with(cx, shape, Moves::default())
    }

    fn opened_with(
        cx: &mut TestAppContext,
        shape: (usize, usize, f32),
        moves: Moves,
    ) -> &mut gpui::VisualTestContext {
        opened_asking(cx, shape, (moves, Asked::default()))
    }

    fn opened_asking(
        cx: &mut TestAppContext,
        shape: (usize, usize, f32),
        (moves, asked): (Moves, Asked),
    ) -> &mut gpui::VisualTestContext {
        let (tabs, shown, width) = shape;
        cx.update(|cx| {
            ui::init(cx).expect("ui init");
            cx.set_global(Theme::default());
            cx.set_global(Motion::default());
        });
        let (_, cx) = cx.add_window_view(move |_, _| Narrow {
            tabs,
            shown,
            width,
            moves,
            asked,
            scroll: ScrollHandle::new(),
        });
        cx.run_until_parked();
        cx
    }

    fn dragging(
        cx: &mut TestAppContext,
        steps: &[f32],
    ) -> Vec<(String, usize)> {
        let moves = Moves::default();
        let cx = opened_with(cx, (3, 0, 1200.0), Rc::clone(&moves));
        let start = cx
            .debug_bounds("strip-tab-frame-t0")
            .unwrap_or_default()
            .center();
        let left = gpui::MouseButton::Left;
        let at = |step: f32| gpui::point(start.x + px(step), start.y);
        cx.simulate_mouse_down(start, left, Modifiers::none());
        for step in steps {
            cx.simulate_mouse_move(at(*step), Some(left), Modifiers::none());
        }
        let end = steps.last().copied().unwrap_or_default();
        cx.simulate_mouse_up(at(end), left, Modifiers::none());
        moves.take()
    }

    type Case = (&'static str, &'static [f32], Vec<(String, usize)>);

    #[gpui::test]
    fn a_tab_dragged_along_its_bar_is_chosen_then_lands_on_the_closest_slot(
        cx: &mut TestAppContext
    ) {
        let past_both = vec![("t0".to_owned(), CHOSEN), ("t0".to_owned(), 2)];
        let cases: [Case; 4] = [
            ("past t1 and t2", &[210.0, 420.0], past_both.clone()),
            (
                "one fast move over t1, never hovering it",
                &[3.0, 420.0],
                past_both.clone(),
            ),
            ("a single jump past both", &[420.0], past_both),
            (
                "less than six pixels is a click: chosen on release",
                &[2.0, 4.0],
                vec![("t0".to_owned(), CHOSEN)],
            ),
        ];
        for (name, steps, expected) in cases {
            assert_eq!(dragging(cx, steps), expected, "{name}");
        }
    }

    fn left_of(
        cx: &mut gpui::VisualTestContext,
        frame: &'static str,
    ) -> f32 {
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        f32::from(cx.debug_bounds(frame).unwrap_or_default().left())
    }

    #[gpui::test]
    fn a_passed_neighbour_slides_into_the_freed_slot_over_a_quarter_second(
        cx: &mut TestAppContext
    ) {
        let cx = opened_with(cx, (3, 0, 1200.0), Moves::default());
        let (first, second) = (
            left_of(cx, "strip-tab-frame-t0"),
            left_of(cx, "strip-tab-frame-t1"),
        );
        let lifted = cx.debug_bounds("strip-tab-frame-t0").unwrap_or_default();
        let left = gpui::MouseButton::Left;
        let at = |x: f32| gpui::point(lifted.center().x + px(x), lifted.center().y);
        cx.simulate_mouse_down(at(0.0), left, Modifiers::none());
        cx.simulate_mouse_move(at(10.0), Some(left), Modifiers::none());
        cx.simulate_mouse_move(at(second - first + 2.0), Some(left), Modifiers::none());
        let mut seen = vec![left_of(cx, "strip-tab-frame-t1")];
        for step in [125, 125] {
            cx.executor()
                .advance_clock(std::time::Duration::from_millis(step));
            seen.push(left_of(cx, "strip-tab-frame-t1"));
        }
        cx.simulate_mouse_up(at(second - first + 2.0), left, Modifiers::none());
        let (start, mid, end) = (seen[0], seen[1], seen[2]);
        assert!(
            (start - second).abs() < 1.0,
            "starts where it was: {seen:?}"
        );
        assert!(
            first < mid && mid < second,
            "on its way at 125 ms: {seen:?}"
        );
        assert!(
            (end - first).abs() < 1.0,
            "in the freed slot at 250 ms: {seen:?}"
        );
    }

    #[gpui::test]
    fn a_lifted_tab_s_preview_takes_the_tab_s_width(cx: &mut TestAppContext) {
        let cx = opened_with(cx, (1, 0, 1200.0), Moves::default());
        let tab = cx.debug_bounds("strip-tab-frame-t0").unwrap_or_default();
        let left = gpui::MouseButton::Left;
        cx.simulate_mouse_down(tab.center(), left, Modifiers::none());
        let held = gpui::point(tab.center().x + px(40.0), tab.center().y + px(80.0));
        let nudge = gpui::point(tab.center().x + px(10.0), tab.center().y);
        cx.simulate_mouse_move(nudge, Some(left), Modifiers::none());
        cx.simulate_mouse_move(held, Some(left), Modifiers::none());
        cx.run_until_parked();
        let ghost = cx.debug_bounds("drag-ghost").unwrap_or_default();
        cx.simulate_mouse_up(held, left, Modifiers::none());
        assert_eq!(
            ghost.size.width, tab.size.width,
            "develop's overlay copies its source's width"
        );
        assert!(
            ghost.size.height < tab.size.height,
            "and keeps the preview's own height"
        );
    }

    #[gpui::test]
    fn the_more_tabs_caret_appears_only_when_the_tabs_outgrow_the_row(cx: &mut TestAppContext) {
        let crowded = opened(cx, (12, 300.0)).debug_bounds("strip-more").is_some();
        assert!(crowded, "twelve tabs do not fit in 300 px");
    }

    #[gpui::test]
    fn the_more_tabs_entries_are_asked_for_only_when_the_caret_opens_them(cx: &mut TestAppContext) {
        ui::testing::answer_menus(cx, |_| None);
        let asked = Asked::default();
        let entries = Rc::clone(&asked.entries);
        let shape = (12, 0, 400.0);
        let cx = opened_asking(cx, shape, (Moves::default(), asked));
        let caret = cx.debug_bounds("strip-more").unwrap_or_default();
        let before = entries.get();
        cx.simulate_click(caret.center(), Modifiers::none());
        cx.run_until_parked();
        assert_eq!((before, entries.get()), (0, 1), "built on the click");
    }

    #[gpui::test]
    fn a_tab_builds_its_menu_only_when_it_is_right_clicked(cx: &mut TestAppContext) {
        ui::testing::answer_menus(cx, |_| None);
        let asked = Asked::default();
        let menus = Rc::clone(&asked.menus);
        let cx = opened_asking(cx, (12, 0, 1200.0), (Moves::default(), asked));
        let tab = cx
            .debug_bounds("strip-tab-frame-t1")
            .unwrap_or_default()
            .center();
        let before = menus.get();
        cx.simulate_mouse_down(tab, gpui::MouseButton::Right, Modifiers::none());
        cx.simulate_mouse_up(tab, gpui::MouseButton::Right, Modifiers::none());
        cx.run_until_parked();
        assert_eq!(
            (before, menus.get()),
            (0, 1),
            "none of twelve until one is opened"
        );
    }

    #[gpui::test]
    fn a_strip_that_fits_has_no_caret(cx: &mut TestAppContext) {
        let roomy = opened(cx, (2, 800.0)).debug_bounds("strip-more").is_some();
        assert!(!roomy, "two tabs fit in 800 px");
    }

    #[gpui::test]
    fn the_more_tabs_menu_ends_where_its_caret_ends(cx: &mut TestAppContext) {
        let popped = ui::testing::answer_menus(cx, |_| None);
        let cx = opened(cx, (12, 400.0));
        let caret = cx.debug_bounds("strip-more").unwrap_or_default();
        cx.simulate_click(caret.center(), Modifiers::none());
        cx.run_until_parked();
        let popped = popped.borrow();
        let asked: Vec<_> = popped.iter().map(|menu| (menu.at.x, menu.edge)).collect();
        assert_eq!(asked, [(caret.right(), ui::MenuEdge::End)]);
    }

    #[gpui::test]
    fn the_shown_tab_is_scrolled_fully_into_view(cx: &mut TestAppContext) {
        let width = 400.0;
        let cx = opened_showing(cx, (4, 3, width));
        let shown = cx.debug_bounds("strip-tab-frame-t3").unwrap_or_default();
        let caret = cx.debug_bounds("strip-more").unwrap_or_default();
        assert!(shown.left() >= px(0.0), "{shown:?} starts in the row");
        assert!(
            shown.right() < caret.left(),
            "{shown:?} ends before {caret:?}"
        );
    }

    #[gpui::test]
    fn a_bar_with_no_tab_holds_only_the_review_shortcut_split_and_close(cx: &mut TestAppContext) {
        let cx = opened(cx, (0, 800.0));
        assert!(cx.debug_bounds("row-button-add-t0").is_none(), "no +");
        let parts = [
            "row-button-review-t0",
            "row-button-split-t0",
            "row-button-close-ide-t0",
        ];
        let order = parts.map(|part| cx.debug_bounds(part).map(|bounds| bounds.right()));
        assert!(order.iter().all(Option::is_some), "{order:?}");
        assert!(order.is_sorted(), "{order:?}");
        assert!(order[0] > Some(px(700.0)), "they end the row: {order:?}");
    }

    #[gpui::test]
    fn the_strip_ends_with_split_and_close(cx: &mut TestAppContext) {
        let cx = opened(cx, (2, 800.0));
        let mut of = |part| cx.debug_bounds(part).unwrap_or_default();
        let row = of("pane-strip-row");
        let last = of("strip-tab-frame-t1");
        let add = of("row-button-add-t0");
        let split = of("row-button-split-t0");
        let close = of("row-button-close-ide-t0");
        assert!(add.left() >= last.right(), "+ after the last tab: {add:?}");
        assert!(split.right() <= close.left(), "split before close");
        assert_eq!(close.right(), row.right() - px(6.0), "close ends the row");
        assert_eq!(last.size.height, px(30.0), "tab height");
    }

    #[gpui::test]
    fn the_tabs_lead_then_the_plus_then_review_split_and_close(cx: &mut TestAppContext) {
        let cx = opened(cx, (2, 800.0));
        let parts = [
            "strip-tab-frame-t0",
            "row-button-add-t0",
            "row-button-review-t0",
            "row-button-split-t0",
            "row-button-close-ide-t0",
        ];
        let order = parts.map(|part| cx.debug_bounds(part).map(|bounds| bounds.left()));
        assert!(order.iter().all(Option::is_some), "{order:?}");
        assert!(order.is_sorted(), "{order:?}");
    }
}
