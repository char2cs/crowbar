use gpui::{
    Bounds, Context, Decorations, IntoElement, ParentElement as _, Pixels, Point, Styled as _,
    Window, div, px,
};
use layout::{Command, TabId};
use protocol::{PaneId, WindowHeader};
use ui::{IconButton, IconName};

use super::pip_frame::content_origin;
use crate::shell::shell_view::ShellView;
use crate::shell::window::traffic_lights;

pub(in crate::shell::shell_view::pips) const ROW: f32 = ideshell::STRIP_HEIGHT;
// PLATFORM: macos draws its close button fourteen points wide at the traffic-light inset; elsewhere the button is ours.
#[cfg(target_os = "macos")]
const LEAD: f32 = 38.0;
#[cfg(not(target_os = "macos"))]
const LEAD: f32 = 44.0;
const CLOSE_INSET: f32 = 8.0;
const CLOSE_SIZE: f32 = 28.0;

fn corner_for(
    stage: Bounds<Pixels>,
    content: Point<Pixels>,
    decorations: Decorations,
) -> Option<WindowHeader> {
    let inset = LEAD - f32::from(stage.origin.x - content.x);
    let height = ROW - f32::from(stage.origin.y - content.y);
    let reaches = inset > 0.0 && height > 0.0;
    reaches.then_some(WindowHeader {
        inset,
        height,
        close: matches!(decorations, Decorations::Client { .. }),
    })
}

pub(in crate::shell::shell_view::pips) fn corner_in(
    stage: Bounds<Pixels>,
    window: &Window,
) -> Option<WindowHeader> {
    corner_for(stage, content_origin(window), window.window_decorations())
}

pub(in crate::shell::shell_view::pips) fn lights_shift(
    corner: Option<WindowHeader>,
    peek: Point<Pixels>,
) -> Point<Pixels> {
    peek + corner.map_or_else(Point::default, |_| traffic_lights::centred_in(ROW))
}

pub(in crate::shell::shell_view::pips) fn close_button(
    (tab, at): (TabId, Point<Pixels>),
    shell: gpui::WeakEntity<ShellView>,
) -> impl IntoElement {
    let close = IconButton::new("pip-close", IconName::X)
        .tooltip("Close")
        .on_click(move |_, _, cx| {
            let closed = shell.update(cx, |shell, cx| shell.close_pip(tab, cx));
            closed.unwrap_or_default();
        });
    let row = (traffic_lights::CHROME_ROW_HEIGHT - CLOSE_SIZE) / 2.0;
    div()
        .absolute()
        .left(px(CLOSE_INSET) + at.x)
        .top(px(row) + at.y)
        .child(close)
}

impl ShellView {
    pub(crate) fn close_pip(
        &mut self,
        tab: TabId,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.apply_from_strip(vec![Command::DockTab { tab }]);
        self.refresh(cx);
    }

    pub(crate) fn close_pips_of(
        &mut self,
        panes: &[PaneId],
        cx: &mut Context<'_, Self>,
    ) {
        let layout = self.state.layout();
        let holds = |tab: &TabId| {
            let held = layout.tab(*tab).map(layout::Tab::pane_ids);
            held.is_some_and(|held| panes.iter().any(|pane| held.contains(pane)))
        };
        let closing: Vec<TabId> = layout.floating().filter(holds).collect();
        for tab in closing {
            self.close_pip(tab, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, size};

    use super::*;

    fn stage(
        x: f32,
        y: f32,
    ) -> Bounds<Pixels> {
        Bounds::new(point(px(x), px(y)), size(px(400.0), px(600.0)))
    }

    fn reach(
        stage: Bounds<Pixels>,
        content: Point<Pixels>,
    ) -> Option<(f32, f32)> {
        let corner = corner_for(stage, content, Decorations::Server);
        corner.map(|corner| (corner.inset, corner.height))
    }

    #[test]
    fn the_corner_reaches_into_the_stage_only_while_nothing_stands_between_them() {
        let none = Point::default();
        let ring = point(px(10.0), px(10.0));
        let whole = Some((LEAD, ROW));
        assert_eq!(reach(stage(0.0, 0.0), none), whole, "at the window corner");
        assert_eq!(
            reach(stage(10.0, 10.0), ring),
            whole,
            "inside a drawn frame"
        );
        assert_eq!(
            reach(stage(240.0, 0.0), none),
            None,
            "past a docked sidebar"
        );
        let sliding = Some((LEAD - 10.0, ROW));
        assert_eq!(
            reach(stage(10.0, 0.0), none),
            sliding,
            "a sidebar sliding open"
        );
        let tiling = gpui::Tiling::default();
        let drawn = corner_for(stage(0.0, 0.0), none, Decorations::Client { tiling });
        assert!(
            drawn.is_some_and(|corner| corner.close),
            "an app-drawn button"
        );
    }

    #[test]
    fn the_button_centres_on_the_header_row_or_stays_in_the_sidebar_row() {
        let peek = point(px(3.0), px(3.0));
        let pane = WindowHeader::default();
        assert_eq!(lights_shift(None, peek), peek, "the sidebar's row");
        assert_eq!(
            lights_shift(Some(pane), peek),
            peek + traffic_lights::centred_in(ROW),
            "the header's row"
        );
    }
}
