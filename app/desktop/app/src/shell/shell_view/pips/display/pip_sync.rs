use gpui::{Context, Entity, Window};
use layout::TabId;
use layoutview::LayoutView;
use panehost::{FrozenPage, PaneWindow};
use protocol::PaneId;
use ui::Theme;

use crate::panes::strip::tracking::focus::active_file::active_file_of;
use crate::panes::strip::tracking::focus::focused_chat::chat_of_tab;
use crate::panes::surface::content::setting::pane_theme;
use crate::panes::surface::content::source::holes::{local_of, overlays, visible_panes};
use crate::shell::shell_state::bridge::host::state::host_settings::window_look;
use crate::shell::shell_state::seat::FloatingWindows;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::space::measured::Measured;
use crate::shell::shell_view::panel::navigation::sidebar::panel::sidebar_panel::panel_pane;
use crate::shell::shell_view::pips::pip::Pip;
use crate::shell::window::frame::pixels;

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

    pub(crate) fn seat_drawing(
        &self,
        panel: &PaneId,
    ) -> Seat {
        let drawn = self.state.host().window_of(panel);
        let mut seats = self.seat_parents().into_iter();
        let found = seats.find_map(|(seat, parent)| (Some(parent) == drawn).then_some(seat));
        found.unwrap_or_else(|| self.state.seat())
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
        let mut turned = false;
        for (tab, pip) in &self.pane_area.pips.0 {
            let shown = layout.tab(*tab);
            let chat = shown.and_then(|shown| chat_of_tab(layout, shown));
            turned |= self.data.follow(pip.follower, chat.as_deref());
            let active = shown.and_then(|shown| active_file_of(layout, shown));
            pip.show((shown.cloned(), active), cx);
        }
        if turned {
            self.follow_panel_status();
        }
    }

    pub(crate) fn floating_windows(
        &self,
        cx: &Context<'_, Self>,
    ) -> FloatingWindows {
        let pips = self.pane_area.pips.0.iter();
        let placed =
            pips.filter_map(|(tab, pip)| Some((*tab, self.floating_window((*tab, pip), cx)?)));
        placed.collect()
    }

    fn floating_window(
        &self,
        (tab, pip): (TabId, &Pip),
        cx: &Context<'_, Self>,
    ) -> Option<PaneWindow> {
        let (parent, area) = pip.placement?;
        let view = pip.layout.read(cx);
        let mut visible =
            visible_panes(view.holes(local_of(area)), area, |at| view.header_room(at));
        visible.extend(panel_pane(&pip.sidebar, Some(tab.0), cx));
        let layout = self.state.layout();
        let webviews = &self.source.native().settings().webviews;
        visible.extend(webviews.visible_in(layout, layout.tab(tab)));
        let overlays = overlays(pip.cover.read(cx), view.handle_hole(cx), area);
        let look = panehost::WindowLook {
            sidebar_background: pip.ground.map(pane_theme::page_color),
            ..window_look(Theme::in_window(pip.id(), cx), pip.width)
        };
        let window = PaneWindow::new(parent, visible)
            .with_overlays(overlays)
            .with_look(look);
        Some(window)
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
                pip.corner =
                    crate::shell::shell_view::pips::chrome::pip_corner::corner_in(bounds, window);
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

    use gpui::{Context, Window};
    use layout::TabId;
    use protocol::{OpenMode, PaneFrame, PaneId, PaneOpen, PaneTypeId, Params};

    use crate::shell::shell_state::seat::Seat;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::pips::test_support::{
        FLOATING, MAIN, Popped, float, panel_of, popped, tabs, with_two_tabs,
    };
    use crate::shell::shell_view::test_support::{Opened, tab_of, view_of, with_changes_panel};
    use crate::system::test_support::{GIT_REVIEW, open_chat};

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

    fn parent_of_view(
        opened: &Opened,
        view: webview::Id,
    ) -> Option<webview::ParentWindow> {
        let placed = |call: &webview::Call| match call {
            webview::Call::Create { id, parent, .. } | webview::Call::Reparent { id, parent } => {
                (*id == view).then_some(*parent)
            },
            _ => None,
        };
        opened.mock.calls().iter().rev().find_map(placed)
    }

    fn open_changes_in(
        (shell, tab): (&mut ShellView, TabId),
        window: &mut Window,
        cx: &mut Context<'_, ShellView>,
    ) {
        let mode = sidebar::Mode::Extension(sidebar::ExtensionPanel::new("git", "changes"));
        let sidebar = shell.sidebar_of(Seat::Pinned(tab)).clone();
        sidebar.update(cx, |sidebar, cx| {
            sidebar.choose_mode(mode, cx);
            sidebar.toggle(window, cx);
        });
    }

    #[gpui::test]
    fn an_extension_panel_chosen_in_a_floating_sidebar_is_placed_in_that_window(
        cx: &mut TestAppContext
    ) {
        let (mut opened, panel) = with_changes_panel(cx);
        let tab = tab_of(&mut opened, "t1");
        let view = view_of(&mut opened, &panel);
        assert_eq!(parent_of_view(&opened, view), Some(MAIN), "docked first");
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        let shell = opened.shell.clone();
        pip.simulate_resize(gpui::size(gpui::px(1200.0), gpui::px(800.0)));
        shell.update_in(&mut pip, |shell, window, cx| {
            open_changes_in((shell, tab), window, cx);
        });
        pip.run_until_parked();
        let own = view_of(&mut opened, &panel_of(&panel, tab));
        assert_eq!(parent_of_view(&opened, own), Some(FLOATING));
        assert_ne!(own, view, "a page of its own");
    }

    fn page_says(
        opened: &mut Opened,
        (panel, text): (&PaneId, String),
    ) {
        let message = panehost::IpcMessage {
            pane: panel.clone(),
            text,
        };
        let shell = opened.shell.clone();
        let window = shell.read_with(&opened.window, |shell, _| {
            shell.window_of_seat(shell.seat_of_pane(panel))
        });
        let heard = window.update(&mut opened.window, |_, window, cx| {
            shell.update(cx, |shell, cx| shell.on_ipc(message, window, cx));
        });
        heard.unwrap();
        opened.window.run_until_parked();
    }

    fn floating_with_changes(cx: &mut TestAppContext) -> (Opened, PaneId, TabId) {
        let (mut opened, panel) = with_changes_panel(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            open_chat(&mut shell.state, "t2");
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
        let tab = tab_of(&mut opened, "t1");
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        pip.simulate_resize(gpui::size(gpui::px(1200.0), gpui::px(800.0)));
        let shell = opened.shell.clone();
        shell.update_in(&mut pip, |shell, window, cx| {
            open_changes_in((shell, tab), window, cx);
        });
        pip.run_until_parked();
        (opened, panel_of(&panel, tab), tab)
    }

    fn review_of_tab(
        opened: &Opened,
        tab: TabId,
    ) -> Option<String> {
        opened.shell.read_with(&opened.window, |shell, _| {
            let layout = shell.state.layout();
            let held = layout.tab(tab)?.pane_ids();
            let mut panes = held.iter().filter_map(|pane| layout.pane(pane));
            let review = panes.find(|found| found.type_id.as_str() == GIT_REVIEW)?;
            review.params.get("threadId").map(str::to_owned)
        })
    }

    #[gpui::test]
    fn a_floating_panel_s_page_keeps_its_window_and_opens_its_tab_there(cx: &mut TestAppContext) {
        let (mut opened, panel, tab) = floating_with_changes(cx);
        let view = view_of(&mut opened, &panel);
        let focus = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
        page_says(&mut opened, (&panel, focus));
        let seat = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.seat());
        assert_eq!(seat, Seat::Pinned(tab), "the seat stays");
        assert_eq!(parent_of_view(&opened, view), Some(FLOATING), "not yanked");
        let open = PaneFrame::Open(PaneOpen {
            type_id: PaneTypeId::new(GIT_REVIEW).unwrap(),
            params: Params::default(),
            file: None,
            url: None,
            mode: OpenMode::Kept,
        });
        page_says(&mut opened, (&panel, protocol::encode(&open).unwrap()));
        assert_eq!(review_of_tab(&opened, tab).as_deref(), Some("t1"));
    }

    const CHANGES: &str = r#"{"extensions":[{"id":"git","name":"Git","sidebars":[{"id":"changes","title":"Changes","icon":"git-branch","entry":"ui/changes.html"}]}]}"#;

    fn both_showing_changes(cx: &mut TestAppContext) -> Popped {
        let mut popped = popped(cx, CHANGES);
        popped.use_window();
        popped
            .pip
            .simulate_resize(gpui::size(gpui::px(1200.0), gpui::px(800.0)));
        popped.choose_changes(Seat::Pinned(popped.floated));
        popped.use_main_window();
        popped.choose_changes(Seat::Main);
        popped
    }

    fn parents(popped: &Popped) -> Vec<webview::ParentWindow> {
        popped
            .panel_pages()
            .into_iter()
            .map(|(_, parent)| parent)
            .collect()
    }

    #[gpui::test]
    fn each_window_keeps_its_own_page_of_a_panel_while_both_show_it(cx: &mut TestAppContext) {
        let mut popped = both_showing_changes(cx);
        assert_eq!(parents(&popped), [MAIN, FLOATING]);
        let shown = popped.panel_pages();
        popped.use_window();
        popped.use_main_window();
        assert_eq!(
            popped.panel_pages(),
            shown,
            "nothing reloads as the keyboard moves"
        );
    }

    #[gpui::test]
    fn a_window_that_closes_takes_its_page_and_leaves_the_main_window_s(cx: &mut TestAppContext) {
        let mut popped = both_showing_changes(cx);
        let main = popped.panel_pages()[0];
        let tab = popped.floated;
        popped
            .opened
            .shell
            .update(&mut popped.opened.window, |shell, cx| {
                shell.dock_pip(tab, cx)
            });
        popped.opened.window.run_until_parked();
        assert_eq!(popped.panel_pages(), [main]);
    }
}
