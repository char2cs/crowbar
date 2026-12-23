mod motion;
mod pointer;
mod render;
mod slots;
mod strip_geometry;

pub use slots::sidebar_state::SidebarState;

use std::ops::Range;
use std::rc::Rc;
use std::time::{Duration, Instant};

use gpui::{
    Bounds, Context, EventEmitter, InteractiveElement, IntoElement, MouseButton, Pixels,
    ScrollHandle, Styled, div,
};
use layout::TabId;
use ui::{CubicBezier, timing};

use crate::gesture::{DragSession, HeldGap, IncomingDrop, NewTab, Press, Settle};
use crate::strip::event::Event;
use crate::tab::TabView;
use crate::tab_bar::motion::easing::merge_ease::MergeEase;
use crate::tab_bar::motion::easing::tab_fades::TabFades;

const HOVER_FADE: Duration = timing::SLOW;

pub struct TabBar {
    pub(crate) tabs: Vec<TabView>,
    pub(crate) active: Option<TabId>,
    pub(crate) sidebar: SidebarState,
    pub(crate) mint: Box<dyn Fn() -> TabId>,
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
    pub(crate) merge: Option<MergeEase>,
    pub(crate) reveal: Option<usize>,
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

    pub fn listed(&self) -> impl Iterator<Item = TabId> + '_ {
        self.tabs.iter().map(|tab| tab.id)
    }

    #[must_use]
    pub fn label_of(
        &self,
        id: TabId,
    ) -> Option<String> {
        let tab = self.tabs.iter().find(|tab| tab.id == id)?;
        let labels: Vec<&str> = tab
            .members
            .iter()
            .map(|member| member.label.as_ref())
            .collect();
        Some(labels.join(", "))
    }

    pub fn new(mint: impl Fn() -> TabId + 'static) -> Self {
        Self {
            tabs: Vec::new(),
            active: None,
            sidebar: SidebarState::default(),
            mint: Box::new(mint),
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
            merge: None,
            reveal: None,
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
            self.reveal = Some(index);
        }
        self.forget_closed(&tabs);
        self.tabs = tabs;
        self.active = active;
        cx.notify();
    }

    fn forget_closed(
        &mut self,
        next: &[TabView],
    ) {
        let ids: Vec<TabId> = next.iter().map(|tab| tab.id).collect();
        self.fills.retain(&ids);
        self.separators.retain(&ids);
    }

    pub fn set_sidebar(
        &mut self,
        sidebar: SidebarState,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar = sidebar;
        cx.notify();
    }

    pub(crate) fn pinned_count(&self) -> usize {
        self.tabs.iter().filter(|tab| tab.pinned).count()
    }

    pub(crate) fn reorder_range(
        &self,
        index: usize,
    ) -> Range<usize> {
        let pinned = self.pinned_count();
        if index < pinned {
            return 0..pinned;
        }
        pinned..self.tabs.len()
    }

    pub(crate) fn allocate_tab(
        &self,
        title: String,
    ) -> NewTab {
        let id = (self.mint)();
        NewTab { id, title }
    }
}

pub(crate) fn position(
    tabs: &[TabView],
    id: TabId,
) -> Option<usize> {
    tabs.iter().position(|tab| tab.id == id)
}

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
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::TestAppContext;
    use layout::TabId;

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
    fn a_tab_made_by_a_drop_takes_its_id_from_the_owner_of_tab_ids(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let ids = bar.update(cx, |bar, _| {
            let first = bar.allocate_tab("One".into());
            let second = bar.allocate_tab("Two".into());
            (first.id, second.id)
        });
        assert_eq!(ids, (TabId(50), TabId(51)), "as the owner hands them out");
    }

    #[gpui::test]
    fn a_new_tab_is_there_in_full_as_soon_as_it_is_listed(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let frozen = std::time::Instant::now();
        bar.update(cx, |bar, cx| {
            bar.clock = Rc::new(move || frozen);
            let tabs = vec![view(1, &["a"]), view(2, &["b"])];
            bar.set_tabs(tabs, Some(TabId(2)), cx);
        });
        cx.run_until_parked();
        let fills = cx.update(|window, _| path_fills(window));
        let pane = cx.update(|_, cx| ui::Theme::of(cx).palette(ui::Surface::Window));
        let full = gpui::Background::from(pane.pane_chrome_bg());
        assert_eq!(fills, [full], "the new tab wears the pane's fill");
    }

    fn path_fills(window: &gpui::Window) -> Vec<gpui::Background> {
        let (mut paints, mut curves, mut tiles) = (Vec::new(), Vec::new(), Vec::new());
        for path in &window.rendered_scene().paths {
            path.append_to(&mut paints, &mut curves, &mut tiles);
        }
        paints.iter().map(|paint| paint.color).collect()
    }

    #[gpui::test]
    fn a_tab_is_named_by_what_its_members_draw(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b", "c"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let named = bar.read_with(cx, |bar, _| [1, 2, 3].map(|id| bar.label_of(TabId(id))));
        let drawn = |labels: &str| Some(labels.to_owned());
        assert_eq!(named, [drawn("a"), drawn("b, c"), None]);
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
}
