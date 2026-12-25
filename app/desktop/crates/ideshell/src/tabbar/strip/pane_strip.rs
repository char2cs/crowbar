use gpui::{
    App, Entity, InteractiveElement, IntoElement, ParentElement, RenderOnce, ScrollHandle,
    SharedString, StatefulInteractiveElement, Styled, Window, canvas, div, px,
};
use protocol::PaneId;
use ui::{IconName, MenuAction, MenuItem, Palette, Placement, Surface, Theme};

use crate::tabbar::action::tab_action::{TabAction, spacer};
use crate::tabbar::action::tab_actions::{StripKeys, TabMove, TabOverflow};
use crate::tabbar::drag::carried_tab::CarriedTab;
use crate::tabbar::drag::strip_pointer;
use crate::tabbar::drag::tab_ghost::TabGhost;
use crate::tabbar::strip::input_mode::InputMode;
use crate::tabbar::strip::overflow_entry::OverflowEntry;
use crate::tabbar::strip::row_button::{RowButton, SIZE as BUTTON_SIZE};
use crate::tabbar::strip::strip_state::StripState;
use crate::tabbar::tab::strip_tab::StripTab;
use crate::tabbar::tab::tab_state::TabState;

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
    pub lead: f32,
    pub drag: Option<TabAction>,
}

impl RenderOnce for PaneStrip {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = &Theme::of(window, cx).palette(Surface::Window);
        let name = self.key.as_str();
        let state = window.use_keyed_state(id_of(name, "state"), cx, |_, cx| StripState::new(cx));
        let shown = shown_of(&self);
        state.update(cx, |state, _| state.scroll = self.scroll);
        let (focus, scroll, overflowing) = {
            let held = state.read(cx);
            (held.focus.clone(), held.scroll.clone(), held.overflowing)
        };
        let mode = StripState::shown_mode(&state, &focus, (window, cx));
        let (keys, measuring, typing, pressing) =
            (self.keys, state.clone(), state.clone(), state.clone());
        let spacer = spacer(self.drag.clone(), self.tabs.len());
        let tabs = ringing(self.tabs, mode);
        let ghost = TabGhost::lifted(&tabs, &state, cx);
        let tabs = (!tabs.is_empty()).then(|| {
            scroller(name, &scroll, self.drag.as_ref())
                .children(CarriedTab::seated(tabs, &state, cx))
                .child(add_button(name, self.add))
        });
        row(name, palette)
            .pl(px(self.lead.max(PAD_X)))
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
            .children(ghost)
            .children(spacer)
            .child(probe(&scroll, (measuring, shown)))
            .child(strip_pointer::probe(state.clone(), self.reorder))
            .children(overflowing.then(|| more_tabs(name, self.overflow, palette)))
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
    drag: Option<&TabAction>,
) -> gpui::Stateful<gpui::Div> {
    let tabs = div()
        .id(id_of(name, "tabs"))
        .debug_selector(|| "pane-strip-tabs".into())
        .flex();
    let tabs = match drag {
        None => tabs.flex_1(),
        Some(_) => tabs.flex_initial(),
    };
    tabs.h_full()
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
    use std::rc::Rc;

    use gpui::{Modifiers, TestAppContext, px};

    use crate::test_support::{Asked, Moves, opened, opened_asking, opened_showing};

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

    fn room_around_the_shown_tab(
        cx: &mut TestAppContext,
        rem: f32,
    ) -> (f32, f32) {
        let cx = opened_showing(cx, (2, 1, 800.0));
        cx.update(|window, _| {
            window.set_rem_size(px(rem));
            window.refresh();
        });
        cx.run_until_parked();
        let tab = cx.debug_bounds("strip-tab-frame-t1").expect("the tab");
        let scrolled = cx.debug_bounds("pane-strip-tabs").expect("the row");
        let above = f32::from(tab.top() - scrolled.top());
        (above, f32::from(scrolled.bottom() - tab.bottom()))
    }

    #[gpui::test]
    fn the_shown_tab_s_frame_has_room_inside_the_scrolled_row(cx: &mut TestAppContext) {
        for rem in [10.7, 16.0, 25.6] {
            let (above, below) = room_around_the_shown_tab(cx, rem);
            assert!(above >= 3.0 && below >= 3.0, "{rem}: {above} {below}");
        }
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
    fn a_bar_with_no_tab_holds_only_split_and_close(cx: &mut TestAppContext) {
        let cx = opened(cx, (0, 800.0));
        assert!(cx.debug_bounds("row-button-add-t0").is_none(), "no +");
        let parts = ["row-button-split-t0", "row-button-close-ide-t0"];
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
    fn the_tabs_lead_then_the_plus_then_split_and_close(cx: &mut TestAppContext) {
        let cx = opened(cx, (2, 800.0));
        let parts = [
            "strip-tab-frame-t0",
            "row-button-add-t0",
            "row-button-split-t0",
            "row-button-close-ide-t0",
        ];
        let order = parts.map(|part| cx.debug_bounds(part).map(|bounds| bounds.left()));
        assert!(order.iter().all(Option::is_some), "{order:?}");
        assert!(order.is_sorted(), "{order:?}");
    }
}
