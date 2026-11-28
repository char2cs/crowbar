mod held;
mod incoming;
mod pointer;
mod preview;
mod render;
mod sidebar_glyph;
mod sidebar_state;
mod slot;
mod tab_fades;

pub use sidebar_state::SidebarState;

use std::rc::Rc;
use std::time::{Duration, Instant};

use gpui::{
    Bounds, Context, EventEmitter, InteractiveElement, IntoElement, MouseButton, Pixels,
    ScrollHandle, Styled, div, px,
};
use layout::TabId;
use ui::{CubicBezier, Motion, timing};

use crate::event::Event;
use crate::gesture::{DragSession, HeldGap, IncomingDrop, NewTab, Press, Settle};
use crate::span::Span;
use crate::strip_metrics::{TABS_TAIL, slots};
use crate::tab::TabView;
use crate::tab_bar::tab_fades::TabFades;

const HOVER_FADE: Duration = timing::SLOW;
const ENTRANCE: Duration = Duration::from_millis(120);
const ENTRANCE_CURVE: CubicBezier = CubicBezier::new(0.0, 0.0, 0.58, 1.0);

pub struct TabBar {
    pub(crate) tabs: Vec<TabView>,
    pub(crate) active: Option<TabId>,
    pub(crate) sidebar: SidebarState,
    pub(crate) next_tab: u64,
    pub(crate) row: Bounds<Pixels>,
    pub(crate) scroll: ScrollHandle,
    pub(crate) press: Option<Press>,
    pub(crate) drag: Option<DragSession>,
    pub(crate) incoming: Option<IncomingDrop>,
    pub(crate) gap: Option<HeldGap>,
    pub(crate) settle: Option<Settle>,
    pub(crate) hovered: Option<TabId>,
    pub(crate) fills: TabFades,
    pub(crate) separators: TabFades,
    pub(crate) entrances: TabFades,
    pub(crate) clock: Rc<dyn Fn() -> Instant>,
}

impl std::fmt::Debug for TabBar {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("TabBar")
            .field("tabs", &self.tabs.len())
            .field("active", &self.active)
            .finish_non_exhaustive()
    }
}

impl EventEmitter<Event> for TabBar {}

impl TabBar {
    #[must_use]
    pub fn has_tabs(&self) -> bool {
        !self.tabs.is_empty()
    }

    pub fn new(first_free_tab: TabId) -> Self {
        Self {
            tabs: Vec::new(),
            active: None,
            sidebar: SidebarState::default(),
            next_tab: first_free_tab.0,
            row: Bounds::default(),
            scroll: ScrollHandle::new(),
            press: None,
            drag: None,
            incoming: None,
            gap: None,
            settle: None,
            hovered: None,
            fills: TabFades::new(HOVER_FADE, CubicBezier::EASE),
            separators: TabFades::new(HOVER_FADE, CubicBezier::EASE),
            entrances: TabFades::new(ENTRANCE, ENTRANCE_CURVE),
            clock: Rc::new(Instant::now),
        }
    }

    pub fn set_tabs(
        &mut self,
        tabs: Vec<TabView>,
        active: Option<TabId>,
        cx: &mut Context<'_, Self>,
    ) {
        if self.tabs == tabs && self.active == active {
            return;
        }
        let changed = self.active != active;
        if let (true, Some(index)) = (changed, active.and_then(|id| position(&tabs, id))) {
            self.scroll.scroll_to_item(index);
        }
        self.follow_entrances(&tabs, cx);
        self.tabs = tabs;
        self.active = active;
        cx.notify();
    }

    fn follow_entrances(
        &mut self,
        next: &[TabView],
        cx: &Context<'_, Self>,
    ) {
        let ids: Vec<TabId> = next.iter().map(|tab| tab.id).collect();
        self.fills.retain(&ids);
        self.separators.retain(&ids);
        self.entrances.retain(&ids);
        let at = ((self.clock)(), Motion::of(cx));
        for id in ids
            .into_iter()
            .filter(|id| position(&self.tabs, *id).is_none())
        {
            self.entrances.enter(id, at);
        }
    }

    pub fn set_sidebar(
        &mut self,
        sidebar: SidebarState,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar = sidebar;
        cx.notify();
    }

    pub(crate) fn allocate_tab(
        &mut self,
        title: String,
    ) -> NewTab {
        let id = TabId(self.next_tab);
        self.next_tab += 1;
        NewTab { id, title }
    }

    pub(crate) fn strip_left(&self) -> Pixels {
        let (padding, _) = self.sidebar.padding();
        let (toggle, _) = self.sidebar.toggle_widths();
        self.row.origin.x + px(padding + toggle)
    }

    pub(crate) fn strip_width(&self) -> f32 {
        let (left, right) = self.sidebar.padding();
        let (lead, trail) = self.sidebar.toggle_widths();
        let taken = left + right + lead + trail + TABS_TAIL;
        (f32::from(self.row.size.width) - taken).max(0.0)
    }

    pub(crate) fn slot_spans(&self) -> Vec<Span> {
        slots(self.tabs.len(), self.strip_width())
    }
}

pub(crate) fn position(
    tabs: &[TabView],
    id: TabId,
) -> Option<usize> {
    tabs.iter().position(|tab| tab.id == id)
}

// PLATFORM: linux hands the move to the window manager through _NET_WM_MOVERESIZE.
pub(crate) fn window_grip() -> impl IntoElement {
    div()
        .id("tab-strip-grip")
        .flex_1()
        .min_w_0()
        .h_full()
        .on_mouse_down(MouseButton::Left, ui::drag_window)
}

#[cfg(test)]
mod tests {
    use crate::strip_metrics::LIGHTS_PADDING;
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::TestAppContext;
    use layout::TabId;

    use super::*;
    use crate::test_support::{open, view};

    #[gpui::test]
    fn the_strip_keeps_its_row_with_no_tabs(cx: &mut TestAppContext) {
        let harness = open(cx, Vec::new(), 1);
        let (bar, cx) = (harness.bar, harness.cx);
        bar.read_with(cx, |bar, _| {
            assert_eq!(f32::from(bar.row.size.height), 44.0);
        });
    }

    #[gpui::test]
    fn tabs_created_by_a_drop_get_ids_counting_up_from_the_first_free_one(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let ids = bar.update(cx, |bar, _| {
            let first = bar.allocate_tab("One".into());
            let second = bar.allocate_tab("Two".into());
            (first.id, second.id)
        });
        assert_eq!(ids, (TabId(50), TabId(51)), "50 then 51");
    }

    #[gpui::test]
    fn the_same_tabs_again_do_not_redraw_the_strip(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let notified = Rc::new(Cell::new(0));
        let count = Rc::clone(&notified);
        let _watch = cx.update(|_, cx| cx.observe(&bar, move |_, _| count.set(count.get() + 1)));
        bar.update(cx, |bar, cx| {
            bar.set_tabs(vec![view(1, &["a"])], Some(TabId(1)), cx);
        });
        assert_eq!(notified.get(), 0, "identical tabs");
        bar.update(cx, |bar, cx| {
            bar.set_tabs(vec![view(1, &["b"])], Some(TabId(1)), cx);
        });
        assert_eq!(notified.get(), 1, "a changed member");
    }

    fn measured(bar: &TabBar) -> (f32, f32) {
        let (left, width) = (f32::from(bar.row.origin.x), f32::from(bar.row.size.width));
        (
            f32::from(bar.strip_left()) - left,
            bar.strip_width() - width,
        )
    }

    #[gpui::test]
    fn the_strip_starts_after_the_padding_and_the_leading_toggle(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let cases = [
            (SidebarState::Open, 28.0, 28.0 + 8.0),
            (
                SidebarState::ClosedLeft,
                LIGHTS_PADDING + 42.0,
                LIGHTS_PADDING + 8.0 + 42.0,
            ),
            (
                SidebarState::OpenRight,
                LIGHTS_PADDING,
                LIGHTS_PADDING + 20.0,
            ),
            (
                SidebarState::ClosedRight,
                LIGHTS_PADDING,
                LIGHTS_PADDING + 20.0 + 34.0,
            ),
        ];
        for (state, start, taken) in cases {
            bar.update(cx, |bar, cx| bar.set_sidebar(state, cx));
            cx.run_until_parked();
            let (from, width) = bar.read_with(cx, |bar, _| measured(bar));
            assert_eq!(from, start, "{state:?}");
            assert_eq!(width, -taken - 6.0, "{state:?}");
        }
    }
}
