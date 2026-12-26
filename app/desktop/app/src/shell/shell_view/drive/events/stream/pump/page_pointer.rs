use gpui::{Context, MouseMoveEvent, PlatformInput, Window, point, px};
use layout::TabId;
use panehost::PaneWindow;
use protocol::PaneId;

use crate::panes::surface::content::setting::single_precision::single_precision;
use crate::shell::shell_view::ShellView;

pub(crate) type PageSpot = (
    Option<TabId>,
    webview::ParentWindow,
    gpui::Point<gpui::Pixels>,
);

impl ShellView {
    pub(super) fn replay_pointer(
        &self,
        pointer: Option<(PaneId, f64, f64)>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((pane, x, y)) = pointer else {
            return;
        };
        if let Some((_, _, position)) = self.window_point(&pane, (x, y), cx) {
            pointer_moved(position, window, cx);
        }
    }

    pub(crate) fn window_point(
        &self,
        pane: &PaneId,
        (x, y): (f64, f64),
        cx: &mut Context<'_, Self>,
    ) -> Option<PageSpot> {
        let main = self.pane_area.placement.map(|(parent, area)| {
            let window = PaneWindow::new(parent, self.shown_panes(area, cx));
            (None, window)
        });
        let floating = self.floating_windows(cx).into_iter();
        let mut windows = main
            .into_iter()
            .chain(floating.map(|(tab, window)| (Some(tab), window)));
        windows.find_map(|(seat, window)| {
            let origin = window.visible.iter().find(|shown| &shown.pane == pane)?;
            let at = point(
                px(single_precision(origin.page.x + x)),
                px(single_precision(origin.page.y + y)),
            );
            Some((seat, window.parent, at))
        })
    }
}

fn pointer_moved(
    position: gpui::Point<gpui::Pixels>,
    window: &mut Window,
    cx: &mut gpui::App,
) {
    let modifiers = window.modifiers();
    let event = PlatformInput::MouseMove(MouseMoveEvent {
        position,
        pressed_button: None,
        modifiers,
    });
    window.dispatch_event(event, cx);
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::shell_view::pips::test_support::{float, tabs, with_two_tabs};
    use crate::shell::shell_view::test_support::open_started_shell;
    use crate::shell::shell_view::test_support::view_of;

    #[gpui::test]
    fn a_pointer_move_over_a_page_moves_the_window_pointer_over_the_same_spot(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let pane = opened.pane.clone();
        let view = view_of(&mut opened, &pane);
        let moved = webview::PageEvent::PointerMoved { x: 3.5, y: 120.0 };
        opened.mock.simulate_page(view, moved).unwrap();
        opened.window.run_until_parked();
        let position = opened.window.update(|window, _| window.mouse_position());
        assert_eq!(
            position,
            point(px(303.5), px(160.0)),
            "page point plus origin"
        );
    }

    #[gpui::test]
    fn a_pointer_move_over_a_floating_page_moves_the_floating_window_pointer(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        let pane = opened.shell.read_with(&opened.window, |shell, _| {
            shell.state.layout().tab(tab).map(layout::Tab::pane_ids)
        });
        let pane = pane
            .and_then(|panes| panes.first().cloned())
            .expect("a pane");
        let view = view_of(&mut opened, &pane);
        let at = |window: &mut Window| window.mouse_position();
        let before = (
            opened.window.update(|window, _| at(window)),
            pip.update(|window, _| at(window)),
        );
        let moved = webview::PageEvent::PointerMoved { x: 3.5, y: 120.0 };
        opened.mock.simulate_page(view, moved).unwrap();
        opened.window.run_until_parked();
        let after = (
            opened.window.update(|window, _| at(window)),
            pip.update(|window, _| at(window)),
        );
        assert_eq!(after.0, before.0, "the main window's pointer stays");
        assert_ne!(after.1, before.1, "the floating window's pointer moved");
    }
}
