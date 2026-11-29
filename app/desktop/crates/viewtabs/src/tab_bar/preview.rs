use std::time::Instant;

use gpui::{
    AnyElement, App, InteractiveElement as _, IntoElement as _, ParentElement as _, Styled as _,
    Window, div, px,
};
use protocol::PaneId;
use ui::{Motion, Portal, layer};

use crate::gesture::DragSession;
use crate::span::Span;
use crate::strip_metrics::{BODY_INSET, BODY_TOP, body_width, slot_width};
use crate::tab::{MemberView, ShellLook, TabShell};
use crate::tab_bar::TabBar;

const PREVIEW: &str = "tab-preview";
const GHOST: &str = "tab-ghost";
const BAND_MARGIN: f32 = 32.0;

impl TabBar {
    #[must_use]
    pub fn preview(
        &self,
        pane: &PaneId,
    ) -> Option<AnyElement> {
        let tab = self
            .tabs
            .iter()
            .find(|tab| tab.members.iter().any(|member| &member.pane == pane))?;
        let member = self.member(pane)?.clone();
        let width = body_width(slot_width(self.tabs.len() + 1, self.strip_width()));
        let held = self.held_offset();
        let lift = f32::from(u8::from(held.is_none()));
        let look = (self.resting_look(tab.id), width);
        let shell = carried(PREVIEW, vec![member], look).lifted(lift);
        let (dx, dy) = held.unwrap_or_default();
        let preview = div()
            .debug_selector(|| PREVIEW.into())
            .relative()
            .left(px(dx))
            .top(px(dy))
            .child(shell);
        Some(preview.into_any_element())
    }

    pub(crate) fn member(
        &self,
        pane: &PaneId,
    ) -> Option<&MemberView> {
        self.tabs
            .iter()
            .flat_map(|tab| &tab.members)
            .find(|member| &member.pane == pane)
    }

    pub(crate) fn ghost(
        &self,
        at: (Instant, Motion),
    ) -> Option<AnyElement> {
        let drag = self.drag.as_ref()?;
        let tab = self
            .tabs
            .iter()
            .find(|tab| Some(tab.id) == drag.engine.tab())?;
        let pull = self.pull_of(drag);
        let (body, top) = self.held_body(drag);
        let (members, look) = (tab.members.clone(), self.resting_look(tab.id));
        let merged = (!drag.out).then(|| self.merge_of(tab.id, at));
        let place = (body.x, top);
        let build = move |_: &mut Window, _: &mut App| {
            let mut shell = carried(GHOST, members.clone(), (look, body.width)).lifted(pull);
            shell.merged = merged.unwrap_or_default();
            ui::Shaped::seen(placed(shell, place), ui::radius::LG)
        };
        let ghost = Portal::here(GHOST, build)
            .priority(layer::TOOLTIP)
            .float(ui::Float::Drag);
        Some(div().absolute().inset_0().child(ghost).into_any_element())
    }

    pub(crate) fn held_body(
        &self,
        drag: &DragSession,
    ) -> (Span, f32) {
        let strip = f32::from(self.strip_left() - self.row.origin.x);
        let left = self.held_x(drag) + f32::from(self.scroll.offset().x) + strip;
        let body = Span {
            x: left + BODY_INSET,
            width: body_width(slot_width(self.tabs.len(), self.strip_width())),
        };
        (body, ghost_y(self.pointer_y(drag), BODY_TOP, drag.grab_y))
    }

    pub(crate) fn let_go_x(
        &self,
        drag: &DragSession,
    ) -> f32 {
        if drag.out {
            return drag.engine.ghost_x(self.content_x(drag.pointer));
        }
        self.held_x(drag)
    }

    pub(crate) fn held_x(
        &self,
        drag: &DragSession,
    ) -> f32 {
        let x = self.content_x(drag.pointer);
        drag.engine.eased_x(x, self.pull_of(drag))
    }

    fn pull_of(
        &self,
        drag: &DragSession,
    ) -> f32 {
        pull(self.pointer_y(drag), BODY_TOP, drag.grab_y)
    }

    fn pointer_y(
        &self,
        drag: &DragSession,
    ) -> f32 {
        f32::from(drag.pointer.y - self.row.origin.y)
    }
}

fn carried(
    id: &'static str,
    members: Vec<MemberView>,
    (look, width): (ShellLook, f32),
) -> TabShell {
    TabShell {
        id: id.into(),
        members,
        look,
        width,
        hover: 1.0,
        merged: (0.0, 0.0),
        lift: 0.0,
        on_close: None,
    }
}

fn placed(
    shell: TabShell,
    (left, top): (f32, f32),
) -> gpui::Div {
    div()
        .debug_selector(|| GHOST.into())
        .absolute()
        .left(px(left))
        .top(px(top))
        .child(shell)
}

#[must_use]
fn pull(
    pointer_y: f32,
    row_top: f32,
    grab_y: f32,
) -> f32 {
    let delta = pointer_y - grab_y - row_top;
    (delta.abs() / BAND_MARGIN).clamp(0.0, 1.0)
}

#[must_use]
fn ghost_y(
    pointer_y: f32,
    row_top: f32,
    grab_y: f32,
) -> f32 {
    let delta = pointer_y - grab_y - row_top;
    row_top + delta * pull(pointer_y, row_top, grab_y)
}

#[cfg(test)]
mod tests {
    use gpui::{
        Context, Entity, IntoElement, Modifiers, MouseButton, ParentElement as _, Render,
        Styled as _, TestAppContext, Window, div, point, px, size,
    };
    use protocol::PaneId;

    use crate::tab_bar::TabBar;

    use crate::strip_metrics::{BODY_HEIGHT, SLOT_MAX, body_width};
    use crate::test_support::{open, open_floating, view};

    struct Previewed(Entity<TabBar>);

    impl Render for Previewed {
        fn render(
            &mut self,
            _window: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let preview = self.0.read(cx).preview(&PaneId::new("b").expect("id"));
            div().flex().items_start().children(preview)
        }
    }

    #[gpui::test]
    fn a_member_previews_as_a_tab_as_wide_as_a_tab_joining_the_strip(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.simulate_resize(size(px(611.0), px(400.0)));
        cx.run_until_parked();
        let joined = bar.read_with(cx, |bar, _| bar.strip_width() / 3.0);
        assert!(joined < SLOT_MAX, "the strip is narrow enough to share");
        let (_, lifted) = cx.add_window_view(|_, _| Previewed(bar));
        lifted.run_until_parked();
        let bounds = lifted
            .debug_bounds("tab-preview")
            .expect("a preview is drawn");
        assert_eq!(bounds.size.width, px(body_width(joined)), "joined width");
        assert_eq!(bounds.size.height, px(BODY_HEIGHT), "a tab's height");
    }

    fn held_preview_origin(
        at: gpui::Point<gpui::Pixels>,
        cx: &mut TestAppContext,
    ) -> gpui::Point<gpui::Pixels> {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["a2", "b"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.simulate_resize(size(px(611.0), px(400.0)));
        cx.run_until_parked();
        let subject = layout::DragSubject::Pane(PaneId::new("b").expect("id"));
        bar.update(cx, |bar, cx| bar.hover_at((at, Some(&subject)), cx));
        let (_, lifted) = cx.add_window_view(|_, _| Previewed(bar));
        lifted.run_until_parked();
        lifted
            .debug_bounds("tab-preview")
            .expect("a preview is drawn")
            .origin
    }

    #[gpui::test]
    fn a_member_held_over_the_strip_is_pinned_to_the_tab_row(cx: &mut TestAppContext) {
        let low_in_the_row = point(px(-3.0 + 250.0), px(35.0));
        let origin = held_preview_origin(low_in_the_row, cx);
        assert_eq!(origin, point(px(0.0), px(8.0 - 20.0)), "raised");
    }

    #[gpui::test]
    fn a_pane_no_tab_lists_has_no_preview(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let unlisted = PaneId::new("z").expect("id");
        let preview = harness
            .bar
            .read_with(harness.cx, |bar, _| bar.preview(&unlisted).is_none());
        assert!(preview, "nothing to preview");
    }

    #[gpui::test]
    fn a_tab_dragged_out_of_the_strip_is_drawn_in_the_window_and_hides_the_web_views(
        cx: &mut TestAppContext
    ) {
        let tabs = vec![view(1, &["a"]), view(2, &["b"])];
        let mut floating = open_floating(cx, tabs, 1);
        let window = &mut floating.window;
        let none = Modifiers::none();
        window.simulate_mouse_down(point(px(128.0), px(21.0)), MouseButton::Left, none);
        window.simulate_mouse_move(point(px(150.0), px(21.0)), MouseButton::Left, none);
        window.simulate_mouse_move(point(px(400.0), px(300.0)), MouseButton::Left, none);
        window.run_until_parked();
        assert!(window.debug_bounds("tab-ghost").is_some(), "in the window");
        assert!(ui::testing::covered(window).0, "every web view is hidden");
    }

    const BAND_CASES: &[(f32, f32, &str)] = &[
        (26.0, 5.0, "level with the row"),
        (42.0, 13.0, "halfway eased"),
        (226.0, 205.0, "free beyond the margin"),
    ];

    #[test]
    fn the_ghost_is_pinned_to_the_row_near_it_and_free_far_from_it() {
        for (pointer_y, expected, name) in BAND_CASES {
            assert_eq!(super::ghost_y(*pointer_y, 5.0, 21.0), *expected, "{name}");
        }
    }

    type Paint = (Option<gpui::Hsla>, gpui::Hsla);

    fn painted_within(
        cx: &mut gpui::VisualTestContext,
        selector: &'static str,
    ) -> Vec<Paint> {
        let area = cx.debug_bounds(selector).expect(selector);
        cx.update(|window, _| paints_in(window, area))
    }

    fn paints_in(
        window: &mut Window,
        area: gpui::Bounds<gpui::Pixels>,
    ) -> Vec<Paint> {
        let scale = window.scale_factor();
        let logical = |value: gpui::ScaledPixels| value.as_f32() / scale;
        let across = f32::from(area.left())..f32::from(area.right());
        let quads = window.painted_quads().into_iter();
        let bodies = quads.filter(|quad| {
            let tall = logical(quad.bounds.size.height) - BODY_HEIGHT;
            tall.abs() < 0.5 && across.contains(&logical(quad.bounds.origin.x))
        });
        let paints = bodies.map(|quad| (quad.background.as_solid(), quad.border_color));
        let mut paints: Vec<Paint> = paints.collect();
        paints.dedup();
        paints
    }

    fn grounds_within(
        cx: &mut gpui::VisualTestContext,
        selector: &'static str,
    ) -> Vec<gpui::Hsla> {
        let area = cx.debug_bounds(selector).expect(selector);
        cx.update(|window, cx| {
            let chrome = ui::Theme::of(cx).palette(ui::Surface::Chrome);
            let ground = chrome.sidebar_solid();
            let scale = window.scale_factor();
            let wanted = f32::from(area.size.width) * scale;
            let quads = window.painted_quads().into_iter();
            let around = quads.filter(|quad| quad.bounds.size.width.as_f32() >= wanted);
            let fills = around.filter_map(|quad| quad.background.as_solid());
            let mut grounds: Vec<_> = fills.filter(|fill| *fill == ground).collect();
            grounds.dedup();
            grounds
        })
    }

    fn dragged_to(
        cx: &mut TestAppContext,
        to: gpui::Point<gpui::Pixels>,
    ) -> Vec<gpui::Hsla> {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 1);
        let cx = harness.cx;
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let grab = cx.debug_bounds("tab-slot-1").expect("slot").center();
        let none = Modifiers::none();
        cx.simulate_mouse_down(grab, MouseButton::Left, none);
        cx.simulate_mouse_move(grab + point(px(8.0), px(0.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(to, MouseButton::Left, none);
        cx.run_until_parked();
        grounds_within(cx, "tab-ghost")
    }

    #[gpui::test]
    fn a_tab_carried_off_the_strip_stands_on_the_colour_its_ink_was_chosen_against(
        cx: &mut TestAppContext
    ) {
        let level = dragged_to(cx, point(px(300.0), px(21.0)));
        assert_eq!(level, Vec::new(), "on the strip it is the strip's tab");
        let away = dragged_to(cx, point(px(300.0), px(300.0)));
        assert_eq!(away.len(), 1, "over the panes: {away:?}");
        assert!((away[0].a - 1.0).abs() < f32::EPSILON, "opaque: {away:?}");
    }

    #[gpui::test]
    fn a_pane_s_preview_stands_on_that_colour_until_the_strip_takes_it(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["a2", "b"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let (_, lifted) = cx.add_window_view(|_, _| Previewed(bar.clone()));
        lifted.run_until_parked();
        assert_eq!(grounds_within(lifted, "tab-preview").len(), 1, "free");
        let subject = layout::DragSubject::Pane(PaneId::new("b").expect("id"));
        let over_the_strip = (point(px(250.0), px(21.0)), Some(&subject));
        bar.update(lifted, |bar, cx| bar.hover_at(over_the_strip, cx));
        lifted.update(|window, _| window.refresh());
        lifted.run_until_parked();
        assert_eq!(grounds_within(lifted, "tab-preview"), Vec::new(), "held");
    }

    #[gpui::test]
    fn the_dragged_tab_is_painted_as_the_tab_in_the_strip(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["b"])], 1);
        let cx = harness.cx;
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let grab = cx.debug_bounds("tab-slot-1").expect("slot").center();
        let none = Modifiers::none();
        cx.simulate_mouse_move(grab, None, none);
        cx.run_until_parked();
        let resting = painted_within(cx, "tab-slot-1");
        assert_eq!(resting.len(), 1, "the hovered tab's body: {resting:?}");
        cx.simulate_mouse_down(grab, MouseButton::Left, none);
        for step in [8.0, 120.0] {
            let to = grab + point(px(step), px(0.0));
            cx.simulate_mouse_move(to, MouseButton::Left, none);
        }
        cx.run_until_parked();
        let ghost = painted_within(cx, "tab-ghost");
        assert!(ghost.contains(&resting[0]), "{ghost:?}, wanted {resting:?}");
    }
}
