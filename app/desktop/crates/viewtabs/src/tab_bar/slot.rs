use std::rc::Rc;
use std::time::Instant;

use gpui::{
    AnyElement, App, Context, InteractiveElement, IntoElement, MouseButton, ParentElement,
    StatefulInteractiveElement, Styled, Window, div, px,
};
use layout::{Command, TabId};
use ui::{Motion, Surface, Theme};

use crate::event::Event;
use crate::gesture::{DragSession, TabDrop};
use crate::strip_metrics::{BODY_INSET, BODY_TOP, ROW_HEIGHT, body_width};
use crate::tab::{CloseAction, ShellLook, TabShell};
use crate::tab_bar::tab_fades::separator_hidden;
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
        (width, dx): (f32, f32),
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let Some(tab) = self.tabs.get(index) else {
            return div().into_any_element();
        };
        let id = tab.id;
        let at = ((self.clock)(), Motion::of(cx));
        let shell = TabShell {
            id: ("tab", id.0).into(),
            members: tab.members.clone(),
            look: self.look_of(index),
            width: body_width(width),
            hover: self.fills.value(id, 0.0, at),
            merged: self.merged_slot(index, at),
            lift: 0.0,
            on_close: Some(Self::close_action(id, cx)),
        };
        div()
            .id(("slot", id.0))
            .debug_selector(move || format!("tab-slot-{index}"))
            .relative()
            .left(px(dx))
            .flex_none()
            .w(px(width))
            .h(px(ROW_HEIGHT))
            .opacity(self.slot_opacity(id, at))
            .on_hover(Self::hover_action(id, cx))
            .on_mouse_down(
                MouseButton::Left,
                cx.listener(move |this, event, _, cx| this.pressed(index, event, cx)),
            )
            .child(Self::separator(self.separators.value(id, 0.0, at), cx))
            .child(
                div()
                    .absolute()
                    .left(px(BODY_INSET))
                    .top(px(BODY_TOP))
                    .child(shell),
            )
            .into_any_element()
    }

    fn merged_slot(
        &self,
        index: usize,
        at: (Instant, Motion),
    ) -> (f32, f32) {
        let (left, right) = self.merged(at);
        let first = f32::from(u8::from(index == 0));
        let last = f32::from(u8::from(index + 1 == self.tabs.len()));
        (left * first, right * last)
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

    fn slot_opacity(
        &self,
        tab: TabId,
        at: (Instant, Motion),
    ) -> f32 {
        let source = self
            .drag
            .as_ref()
            .filter(|drag| drag.engine.tab() == Some(tab))
            .map_or(1.0, DragSession::source_opacity);
        source * self.entrances.value(tab, 1.0, at)
    }

    fn separator(
        shown: f32,
        cx: &Context<'_, Self>,
    ) -> gpui::Div {
        let ink = Theme::of(cx).palette(Surface::Chrome).foreground();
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
        [&self.fills, &self.separators, &self.entrances]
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

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use gpui::{Modifiers, TestAppContext, point, px};
    use layout::TabId;
    use ui::Motion;

    use crate::gesture::{IncomingDrop, TabDrop};
    use crate::tab::ShellLook;
    use crate::tab_bar::TabBar;
    use crate::tab_bar::sidebar_state::SidebarState;
    use crate::test_support::{open, view};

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
        let filled = crate::strip_metrics::LIGHTS_PADDING + 477.0;
        cx.simulate_resize(gpui::size(px(filled), px(400.0)));
        bar.update(cx, |bar, cx| bar.set_sidebar(SidebarState::OpenRight, cx));
        cx.run_until_parked();
        let merged = bar.read_with(cx, |bar, cx| {
            let at = ((bar.clock)(), Motion::of(cx));
            [bar.merged_slot(0, at), bar.merged_slot(1, at)]
        });
        assert_eq!(merged, [(0.0, 0.0), (0.0, 1.0)]);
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
