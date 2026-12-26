mod ghost;
#[cfg(test)]
mod test_support;

use gpui::{
    AnyElement, InteractiveElement as _, IntoElement as _, ParentElement as _, Styled as _, div, px,
};
use protocol::PaneId;

use crate::strip::strip_metrics::{body_width, slot_width};
use crate::tab::{MemberView, ShellLook, TabShell};
use crate::tab_bar::TabBar;

const PREVIEW: &str = "tab-preview";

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
}

pub(super) fn carried(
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
        depth: None,
        lift: 0.0,
        on_close: None,
        on_member_press: None,
        pinned: false,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px, size};
    use protocol::PaneId;

    use super::test_support::Previewed;
    use super::test_support::{assert_floats, grounds_within};
    use crate::strip::strip_metrics::{BODY_HEIGHT, SLOT_MAX, body_width};
    use crate::test_support::{open, view};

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
    fn a_pane_lifted_out_of_its_tab_is_previewed_as_a_floating_tab(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"]), view(2, &["a2", "b"])], 2);
        let (bar, cx) = (harness.bar, harness.cx);
        let (_, lifted) = cx.add_window_view(|_, _| Previewed(bar));
        lifted.run_until_parked();
        assert_floats(lifted, "tab-preview");
    }
}
