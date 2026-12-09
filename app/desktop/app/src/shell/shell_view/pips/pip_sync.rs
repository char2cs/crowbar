use gpui::{Context, Entity, Window};
use layout::TabId;
use layoutview::LayoutView;
use panehost::{FrozenPage, PaneWindow};
use ui::Theme;

use crate::panes::content::holes::{local_of, overlays, visible_panes};
use crate::panes::tracking::active_file::active_file_of;
use crate::panes::tracking::focused_chat::chat_of_tab;
use crate::shell::shell_state::host::host_events::FloatingWindows;
use crate::shell::shell_state::host::host_settings::window_look;
use crate::shell::shell_state::host::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::assembly::stage::measured::Measured;
use crate::shell::window::pixels;

impl ShellView {
    pub(crate) fn seat_parents(&self) -> Vec<(Seat, webview::ParentWindow)> {
        let main = self
            .pane_area
            .placement
            .map(|(parent, _)| (Seat::Main, parent));
        let pips = self.pane_area.pips.0.iter();
        let floating = pips.filter_map(|(tab, pip)| Some((Seat::Pinned(*tab), pip.parent()?)));
        main.into_iter().chain(floating).collect()
    }

    pub(crate) fn every_layout(&self) -> Vec<Entity<LayoutView>> {
        let floating = self.pane_area.pips.0.values().map(|pip| pip.layout.clone());
        std::iter::once(self.layout.clone())
            .chain(floating)
            .collect()
    }

    pub(crate) fn show_floating(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let layout = self.state.layout();
        for (tab, pip) in &self.pane_area.pips.0 {
            let shown = layout.tab(*tab);
            let chat = shown.and_then(|shown| chat_of_tab(layout, shown));
            self.data.follow(pip.follower, chat.as_deref());
            let active = shown.and_then(|shown| active_file_of(layout, shown));
            pip.show((shown.cloned(), active), cx);
        }
    }

    pub(crate) fn floating_windows(
        &self,
        cx: &Context<'_, Self>,
    ) -> FloatingWindows {
        let placed = self.pane_area.pips.0.iter().filter_map(|(tab, pip)| {
            let (parent, area) = pip.placement?;
            let view = pip.layout.read(cx);
            let visible =
                visible_panes(view.holes(local_of(area)), area, |at| view.header_room(at));
            let overlays = overlays(pip.cover.read(cx), view.handle_hole(cx), area);
            let look = window_look(Theme::in_window(pip.id(), cx), pip.width);
            let window = PaneWindow::new(parent, visible)
                .with_overlays(overlays)
                .with_look(look);
            Some((*tab, window))
        });
        placed.collect()
    }

    pub(crate) fn show_floating_frozen(
        &self,
        pages: &[FrozenPage],
        cx: &mut Context<'_, Self>,
    ) {
        for pip in self.pane_area.pips.0.values() {
            let parent = pip.parent();
            let own = pages.iter().filter(|page| Some(page.window) == parent);
            let own: Vec<FrozenPage> = own.cloned().collect();
            pip.frozen.update(cx, |layer, cx| layer.show(own, cx));
        }
    }

    pub(crate) fn on_pip_measured(
        &mut self,
        (tab, Measured(bounds)): (TabId, Measured),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pip) = self.pane_area.pips.0.get_mut(&tab) else {
            return;
        };
        match webview::ParentWindow::from_window(window) {
            Ok(parent) => {
                pip.placement = Some((parent, pixels::to_bounds(bounds)));
                pip.width = ui::app_window_width(window);
                pip.corner = super::pip_chrome::pip_corner::corner_in(bounds, window);
                pip.wear_chrome(cx);
                self.sync(cx);
            },
            Err(error) => {
                tracing::error!(%error, "the picture-in-picture window cannot host web views");
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::shell::shell_view::pips::test_support::{FLOATING, float, tabs, with_two_tabs};

    #[gpui::test]
    fn a_page_menu_in_a_floating_window_pops_over_that_window(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let _pip = float(&mut opened, tab);
        let ask = panehost::MenuAsk::new(
            opened.pane.clone(),
            (vec![webview::MenuEntry::Separator], (1.0, 1.0)),
            Box::new(|_| {}),
        );
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.pop_pane_menu(ask, window, cx);
            });
        let over = opened.mock.calls().into_iter().find_map(|call| match call {
            webview::Call::PopupMenu { parent, .. } => Some(parent),
            _ => None,
        });
        assert_eq!(over, Some(FLOATING), "over the floating window");
    }
}
