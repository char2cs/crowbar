use std::rc::Rc;
use std::time::Instant;

use gpui::{
    AnyElement, App, Context, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, Window, div, px,
};
use layout::{Command, TabId};
use ui::{ClickTarget as _, Motion, Surface, Theme, on_context_click};

use crate::gesture::{DragSession, TabDrop};
use crate::strip::event::Event;
use crate::strip::span::Span;
use crate::strip::strip_metrics::{BODY_INSET, BODY_TOP, JOINED_DEPTH, ROW_HEIGHT, body_width};
use crate::tab::{CloseAction, MemberPress, ShellLook, TabShell, TabView};
use crate::tab_bar::motion::easing::tab_fades::separator_hidden;
use crate::tab_bar::render::menu_action;
use crate::tab_bar::{TabBar, position};

const SEPARATOR_LEFT: f32 = -1.0;
const SEPARATOR_TOP: f32 = 15.0;
const SEPARATOR_WIDTH: f32 = 2.0;
const SEPARATOR_HEIGHT: f32 = 16.0;
const SEPARATOR_RADIUS: f32 = 1.0;
const SEPARATOR_ALPHA: f32 = 0.28;

impl TabBar {
    pub(crate) fn slot(
        &self,
        index: usize,
        placed: (Span, f32),
        (window, cx): (&Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let (span, dx) = placed;
        let Some(tab) = self.tabs.get(index) else {
            return div().into_any_element();
        };
        let (id, width) = (tab.id, span.width);
        let at = ((self.clock)(), Motion::of(cx));
        let body = div()
            .absolute()
            .left(px(BODY_INSET))
            .top(px(BODY_TOP))
            .child(self.shell((index, tab), width, cx));
        let separator = Self::separator(self.separators.value(id, 0.0, at), window, cx);
        let place = Span {
            x: span.x + dx,
            width,
        };
        let shown = self.uncovered(id, place, at);
        let slot = div().id(("slot", id.0));
        on_context_click(slot, menu_action(id, cx))
            .debug_selector(move || format!("tab-slot-{index}"))
            .relative()
            .left(px(dx))
            .flex_none()
            .w(px(width))
            .h(px(ROW_HEIGHT))
            .opacity(self.holding(id).map_or(1.0, DragSession::source_opacity))
            .on_hover(Self::hover_action(id, cx))
            .on_any_mouse_down(
                cx.listener(move |this, event, _, cx| this.pressed((index, None), event, cx)),
            )
            .child(clipped(shown, width, [separator, body]))
            .click_target()
            .into_any_element()
    }

    fn shell(
        &self,
        (index, tab): (usize, &TabView),
        width: f32,
        cx: &mut Context<'_, Self>,
    ) -> TabShell {
        let at = ((self.clock)(), Motion::of(cx));
        let bar = cx.entity();
        let on_member_press: MemberPress = Rc::new(move |member, event, cx| {
            bar.update(cx, |bar, cx| bar.pressed((index, Some(member)), event, cx));
            cx.stop_propagation();
        });
        TabShell {
            id: ("tab", tab.id.0).into(),
            members: tab.members.clone(),
            look: self.look_of(index),
            width: body_width(width),
            hover: self.fills.value(tab.id, 0.0, at),
            merged: self.merge_of(tab.id, at),
            depth: Some(JOINED_DEPTH),
            lift: 0.0,
            on_close: (!tab.pinned).then(|| Self::close_action(tab.id, cx)),
            on_member_press: Some(on_member_press),
            pinned: tab.pinned,
        }
    }

    fn hover_action(
        tab: TabId,
        cx: &mut Context<'_, Self>,
    ) -> impl Fn(&bool, &mut Window, &mut App) + 'static {
        cx.listener(move |this, over, _, cx| {
            let kept = this.hovered.filter(|hovered| *hovered != tab);
            this.hovered = bool::then_some(*over, tab).or(kept);
            cx.notify();
        })
    }

    pub(crate) fn holding(
        &self,
        tab: TabId,
    ) -> Option<&DragSession> {
        self.drag
            .as_ref()
            .filter(|drag| drag.engine.tab() == Some(tab))
    }

    fn separator(
        shown: f32,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> gpui::Div {
        let ink = Theme::of(window, cx).palette(Surface::Chrome).foreground();
        div()
            .absolute()
            .left(px(SEPARATOR_LEFT))
            .top(px(SEPARATOR_TOP))
            .w(px(SEPARATOR_WIDTH))
            .h(px(SEPARATOR_HEIGHT))
            .rounded(px(SEPARATOR_RADIUS))
            .bg(ink.opacity(SEPARATOR_ALPHA * shown))
    }

    pub(crate) fn aim_fades(
        &mut self,
        at: (Instant, Motion),
    ) {
        let place = |id: Option<TabId>| id.and_then(|id| position(&self.tabs, id));
        let (active, hovered) = (place(self.active), place(self.hovered));
        for (index, tab) in self.tabs.iter().enumerate() {
            let lit = hovered == Some(index);
            self.fills.aim(tab.id, f32::from(u8::from(lit)), at);
            let shown = !separator_hidden(index, (active, hovered));
            self.separators.aim(tab.id, f32::from(u8::from(shown)), at);
        }
    }

    pub(crate) fn fading(
        &self,
        at: (Instant, Motion),
    ) -> bool {
        [&self.fills, &self.separators]
            .into_iter()
            .any(|fades| fades.is_running(at))
    }

    pub(crate) fn shift(
        &self,
        index: usize,
        tab: TabId,
        (now, motion): (Instant, Motion),
    ) -> f32 {
        if let Some(drag) = &self.drag {
            return drag.slide(index, now, motion);
        }
        if let Some(gap) = &self.gap {
            return gap.slide(index, now, motion);
        }
        self.settle
            .as_ref()
            .filter(|settle| settle.tab == tab)
            .map_or(0.0, |settle| settle.offset(now, motion))
    }

    fn close_action(
        tab: TabId,
        cx: &mut Context<'_, Self>,
    ) -> CloseAction {
        let view = cx.entity();
        let close = vec![Command::CloseTab { tab }];
        Rc::new(move |_, cx| {
            view.update(cx, |_, cx| cx.emit(Event::Apply(close.clone())));
        })
    }

    pub(crate) fn look_of(
        &self,
        index: usize,
    ) -> ShellLook {
        let Some(tab) = self.tabs.get(index) else {
            return ShellLook::Idle;
        };
        let merging = matches!(self.incoming.as_ref().map(|i| i.drop), Some(TabDrop::Merge(id)) if id == tab.id);
        if merging {
            return ShellLook::MergeTarget;
        }
        self.resting_look(tab.id)
    }

    pub(crate) fn resting_look(
        &self,
        tab: TabId,
    ) -> ShellLook {
        if self.active == Some(tab) {
            return ShellLook::Active;
        }
        ShellLook::Idle
    }
}

fn clipped(
    shown: Span,
    width: f32,
    parts: [gpui::Div; 2],
) -> gpui::Div {
    let inner = div()
        .absolute()
        .top_0()
        .left(px(-shown.x))
        .w(px(width))
        .h_full()
        .children(parts);
    div()
        .absolute()
        .top_0()
        .left(px(shown.x))
        .w(px(shown.width))
        .h_full()
        .overflow_hidden()
        .child(inner)
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use gpui::{Modifiers, MouseButton, TestAppContext, point, px};
    use layout::{Command, TabId};
    use ui::Motion;

    use crate::gesture::{IncomingDrop, TabDrop};
    use crate::strip::event::Event;
    use crate::tab::ShellLook;
    use crate::tab_bar::TabBar;
    use crate::tab_bar::slots::sidebar_state::SidebarState;
    use crate::test_support::{open, pinned, view};

    #[gpui::test]
    fn the_active_tab_is_raised_and_a_merge_target_is_marked(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 2);
        let (bar, cx) = (harness.bar, harness.cx);
        bar.read_with(cx, |bar, _| {
            assert_eq!(bar.look_of(1), ShellLook::Active, "active");
            assert_eq!(bar.look_of(0), ShellLook::Idle, "idle");
        });
        bar.update(cx, |bar, _| {
            bar.incoming = Some(IncomingDrop::new(TabDrop::Merge(TabId(1)), 0.0));
        });
        bar.read_with(cx, |bar, _| {
            assert_eq!(bar.look_of(0), ShellLook::MergeTarget, "merge target");
        });
    }

    #[gpui::test]
    fn only_the_tab_at_an_end_takes_that_end_s_merge(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 2);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let filled = crate::strip::strip_metrics::LIGHTS_PADDING + 477.0;
        cx.simulate_resize(gpui::size(px(filled), px(400.0)));
        bar.update(cx, |bar, cx| bar.set_sidebar(SidebarState::OpenRight, cx));
        cx.run_until_parked();
        let merged = bar.read_with(cx, |bar, cx| {
            let at = ((bar.clock)(), Motion::of(cx));
            [bar.merge_of(TabId(1), at), bar.merge_of(TabId(2), at)]
        });
        assert_eq!(merged, [(0.0, 0.0), (0.0, 1.0)]);
    }

    fn last_body_short_of_the_row(
        cx: &mut TestAppContext,
        (count, active): (u64, u64),
        available: f32,
    ) -> f32 {
        let tabs: Vec<_> = (1..=count).map(|id| view(id, &["a"])).collect();
        let harness = open(cx, tabs.clone(), 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let width = crate::strip::strip_metrics::LIGHTS_PADDING - 3.0 + available;
        cx.simulate_resize(gpui::size(px(width), px(400.0)));
        bar.update(cx, |bar, cx| bar.set_sidebar(SidebarState::OpenRight, cx));
        cx.run_until_parked();
        bar.update(cx, |bar, cx| {
            bar.set_tabs(tabs, Some(TabId(active)), cx);
        });
        cx.run_until_parked();
        let body = cx.debug_bounds("tab-body").expect("body");
        f32::from(px(width) - body.right())
    }

    #[gpui::test]
    fn the_last_tab_of_a_filled_strip_ends_where_a_right_sidebar_s_pane_ends(
        cx: &mut TestAppContext
    ) {
        let widths = (1..=7_u8).flat_map(|count| (0..8_u8).map(move |half| (count, half)));
        let cases = widths.flat_map(|(count, half)| {
            let available = 113.0 * f32::from(count) + 0.5 * f32::from(half);
            [count, 1].map(|active| ((u64::from(count), u64::from(active)), available))
        });
        for (tabs, available) in cases {
            let short = last_body_short_of_the_row(&mut cx.new_app(), tabs, available);
            assert_eq!(short, 0.0, "{tabs:?} in {available}");
        }
    }

    #[gpui::test]
    fn the_last_tab_scrolled_into_view_ends_flush_too(cx: &mut TestAppContext) {
        let short = last_body_short_of_the_row(cx, (6, 6), 300.5);
        assert_eq!(short, 0.0);
    }

    #[gpui::test]
    fn a_body_sits_inside_its_slot_3px_from_each_side_and_8px_down(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let cx = harness.cx;
        let slot = cx.debug_bounds("tab-slot-0").expect("slot");
        let body = cx.debug_bounds("tab-body").expect("body");
        assert_eq!(slot.size, gpui::size(px(240.0), px(44.0)), "slot");
        assert_eq!(slot.origin, point(px(-3.0), px(0.0)), "past the row's end");
        assert_eq!(body.origin - slot.origin, point(px(3.0), px(8.0)), "inset");
        assert_eq!(body.size, gpui::size(px(234.0), px(30.0)), "body");
    }

    #[gpui::test]
    fn a_middle_click_closes_an_unpinned_tab_and_leaves_a_pinned_one(cx: &mut TestAppContext) {
        const CASES: [(f32, usize); 2] = [(120.0, 0), (360.0, 1)];
        let tabs = vec![pinned(1, &["a"]), view(2, &["b"])];
        let harness = open(cx, tabs, 2);
        let cx = harness.cx;
        for (at, closed) in CASES {
            harness.events.borrow_mut().clear();
            let over = point(px(at), px(21.0));
            cx.simulate_mouse_down(over, MouseButton::Middle, Modifiers::none());
            cx.run_until_parked();
            let close = Command::CloseTab { tab: TabId(2) };
            let wanted = vec![Event::Apply(vec![close]); closed];
            assert_eq!(*harness.events.borrow(), wanted, "at {at}");
        }
    }

    fn lit_and_parted(
        bar: &TabBar,
        tab: TabId,
        at: (Instant, Motion),
    ) -> (f32, f32) {
        let fill = bar.fills.value(tab, 0.0, at);
        (fill, bar.separators.value(tab, 0.0, at))
    }

    #[gpui::test]
    fn hovering_a_slot_lights_it_and_hides_the_separators_around_it(cx: &mut TestAppContext) {
        let tabs = (1..=4).map(|id| view(id, &["a"])).collect();
        let harness = open(cx, tabs, 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let over_the_third = point(px(-3.0 + 2.0 * 240.0 + 120.0), px(21.0));
        cx.simulate_mouse_move(over_the_third, None, Modifiers::none());
        cx.run_until_parked();
        let seen = bar.read_with(cx, |bar, cx| {
            let at = ((bar.clock)(), Motion::of(cx));
            [1, 2, 3, 4].map(|id| lit_and_parted(bar, TabId(id), at))
        });
        assert_eq!(seen, [(0.0, 0.0), (0.0, 0.0), (1.0, 0.0), (0.0, 0.0)]);
        cx.simulate_mouse_move(point(px(400.0), px(300.0)), None, Modifiers::none());
        cx.run_until_parked();
        let hovered = bar.read_with(cx, |bar, _| bar.hovered);
        assert_eq!(hovered, None, "left the strip");
    }
}
