use gpui::{
    AnyElement, Context, Div, ElementId, InteractiveElement, IntoElement, MouseButton,
    ParentElement, SharedString, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::Project;
use ui::{HoverFill, Palette, Surface, Theme, Tooltip, radius};

use crate::column::mark_view::{SPACE_TILE, mark_view};
use crate::sidebar::Sidebar;

const SIZE: f32 = 26.0;
const MARGIN: f32 = 6.0;
const IDLE_ALPHA: f32 = 0.8;

impl Sidebar {
    pub(super) fn space_marks(
        &self,
        spaces: &[Project],
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let palette = &Theme::of(cx).palette(Surface::Chrome);
        let active = self.data.active_project();
        let marks: Vec<AnyElement> = spaces
            .iter()
            .filter(|project| Some(&project.id) != active.as_ref())
            .map(|project| Self::space_mark(project, palette, (window, cx)))
            .collect();
        div()
            .debug_selector(|| "space-marks".into())
            .flex()
            .flex_wrap()
            .min_w_0()
            .h(px(SIZE))
            .mx(px(MARGIN))
            .overflow_hidden()
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .child(div().flex_none().w_0().h(px(SIZE)))
            .children(marks)
    }

    fn space_mark(
        project: &Project,
        palette: &Palette,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let group = SharedString::from(format!("space-quick-{}", project.id.as_str()));
        let fill = palette.sidebar_element_hover();
        let tile = HoverFill::new(ElementId::from(group.clone()), fill)
            .apply(mark_frame(project, &group, palette), (window, &mut **cx));
        let picked = project.id.clone();
        let button = tile.on_click(cx.listener(move |this, _, window, cx| {
            this.pick_space(picked.clone(), window, cx);
        }));
        let id = ElementId::from(SharedString::from(format!("tip-{group}")));
        Tooltip::new(id, project.name.clone(), button).into_any_element()
    }
}

fn mark_frame(
    project: &Project,
    group: &SharedString,
    palette: &Palette,
) -> Div {
    let tile = div()
        .opacity(IDLE_ALPHA)
        .group_hover(group.clone(), |style| style.opacity(1.0))
        .child(mark_view(&project.mark, px(SPACE_TILE), palette));
    let selector = group.clone();
    div()
        .debug_selector(move || selector.to_string())
        .group(group.clone())
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(SIZE))
        .rounded(radius::MD)
        .cursor_pointer()
        .child(tile)
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, Entity, Pixels, VisualTestContext};
    use sidebar::DockSide;
    use ui::Motion;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{Recorder, press};

    const NARROWEST: u16 = 250;
    const WIDER: u16 = 420;
    const WIDEST: u16 = 640;
    const EDGE: f32 = 8.0;
    const NAMED: &str = "crowbar-site";
    const LONG: &str = "an-extraordinarily-long-space-name";
    const LENT: [&str; 5] = ["one", "two", "three", "four", "five"];
    const MARKS: [&str; 8] = [
        "space-quick-inv",
        "space-quick-website",
        "space-quick-api",
        "space-quick-one",
        "space-quick-two",
        "space-quick-three",
        "space-quick-four",
        "space-quick-five",
    ];

    fn bounds(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Bounds<Pixels> {
        cx.debug_bounds(selector).expect(selector)
    }

    fn crowded(
        recorder: &Recorder,
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
        current: &str,
    ) {
        for space in LENT.into_iter().chain([current]) {
            recorder.lend("local", space);
        }
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let picked = Command::SelectProject(ProjectId::from(current));
        sidebar.update(cx, |this, cx| this.send(picked, cx));
        cx.run_until_parked();
    }

    fn widen(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
        width: u16,
    ) {
        sidebar.update(cx, |this, cx| {
            this.panel.commit(f32::from(width));
            cx.notify();
        });
        cx.run_until_parked();
    }

    fn whole_marks(cx: &mut VisualTestContext) -> usize {
        let room = bounds(cx, "space-marks");
        let mut shown = 0;
        for selector in MARKS {
            shown += usize::from(shows_whole(bounds(cx, selector), room));
        }
        shown
    }

    fn shows_whole(
        mark: Bounds<Pixels>,
        room: Bounds<Pixels>,
    ) -> bool {
        assert_eq!(mark.size, gpui::size(px(26.0), px(26.0)));
        if mark.top() >= room.bottom() {
            return false;
        }
        let whole = mark.left() >= room.left() && mark.right() <= room.right();
        assert!(whole, "a mark is cut: {mark:?} in {room:?}");
        true
    }

    fn sweep(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) {
        for width in NARROWEST..=WIDER {
            widen(sidebar, cx, width);
            whole_marks(cx);
        }
    }

    #[gpui::test]
    fn only_whole_marks_show_when_the_header_runs_out_of_room(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        crowded(&recorder, &sidebar, cx, LONG);
        for side in [DockSide::Left, DockSide::Right] {
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            sweep(&sidebar, cx);
        }
    }

    #[gpui::test]
    fn the_current_name_stays_whole_and_the_other_marks_give_way(cx: &mut TestAppContext) {
        for side in [DockSide::Left, DockSide::Right] {
            let (recorder, sidebar, cx) = open(&mut *cx, DemoShell::rich());
            crowded(&recorder, &sidebar, cx, NAMED);
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            widen(&sidebar, cx, WIDEST);
            let natural = bounds(cx, "space-button").size.width;
            assert_eq!(whole_marks(cx), MARKS.len(), "{side:?}");
            widen(&sidebar, cx, NARROWEST);
            assert_eq!(bounds(cx, "space-button").size.width, natural, "{side:?}");
            let closed = whole_marks(cx);
            assert!(closed < MARKS.len(), "{side:?}: {closed}");
            press(cx, "space-button");
            assert_eq!(bounds(cx, "space-button").size.width, natural, "{side:?}");
            assert!(whole_marks(cx) >= closed, "{side:?}");
        }
    }

    #[gpui::test]
    fn a_name_longer_than_the_header_ends_inside_it(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        crowded(&recorder, &sidebar, cx, LONG);
        widen(&sidebar, cx, NARROWEST);
        for side in [DockSide::Left, DockSide::Right] {
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            let header = bounds(cx, "sidebar-header");
            let button = bounds(cx, "space-button");
            assert!(button.right() <= header.right() - px(EDGE), "{side:?}");
            assert!(button.left() >= header.left() + px(EDGE), "{side:?}");
        }
    }
}
