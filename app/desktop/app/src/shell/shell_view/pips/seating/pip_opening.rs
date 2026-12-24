use std::collections::BTreeSet;
use std::rc::Rc;

use gpui::{AppContext as _, Context, Pixels, Point, Window, WindowHandle};
use layout::{Command, TabId};
use layoutview::{LayoutView, PaneSource};
use sidebar::{Preferences, Scope};
use sidebarview::Sidebar;

use crate::panes::strip::frozen::frozen_layer::FrozenLayer;
use crate::panes::surface::content::source::shell_pane_source::floating_source::FloatingSource;
use crate::shell::inbox::request::sidebar_requests::SidebarRequests;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::space::stage::Stage;
use crate::shell::shell_view::pips::chrome::pip_options::pip_options;
use crate::shell::shell_view::pips::pip::Pip;
use crate::shell::shell_view::pips::window::pip_parts::PipParts;
use crate::shell::shell_view::pips::window::pip_window::PipWindow;
use crate::shell::window::frame::backdrop::Backdrop;

impl ShellView {
    pub(crate) fn float_tab(
        &mut self,
        tab: TabId,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.apply_from_strip(vec![Command::FloatTab { tab }]);
        self.refresh(cx);
    }

    pub(crate) fn dock_pip(
        &mut self,
        tab: TabId,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(pip) = self.pane_area.pips.0.remove(&tab) {
            self.data.release_follower(pip.follower);
        }
        self.state.apply_from_strip(vec![Command::DockTab { tab }]);
        self.refresh(cx);
    }

    pub(crate) fn follow_floating(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Vec<Pip> {
        let floating: BTreeSet<TabId> = self.state.layout().floating().collect();
        let held: Vec<TabId> = self.pane_area.pips.0.keys().copied().collect();
        let gone = held.into_iter().filter(|tab| !floating.contains(tab));
        let departed = gone
            .filter_map(|tab| self.pane_area.pips.0.remove(&tab))
            .collect();
        let fresh: Vec<TabId> = floating
            .into_iter()
            .filter(|tab| !self.pane_area.pips.0.contains_key(tab))
            .collect();
        for tab in fresh {
            self.open_pip(tab, cx);
        }
        self.show_floating(cx);
        departed
    }

    pub(crate) fn settle_floating(
        &mut self,
        departed: Vec<Pip>,
        cx: &mut Context<'_, Self>,
    ) {
        self.close_pips(departed, cx);
        self.reveal_floating(cx);
    }

    fn close_pips(
        &mut self,
        departed: Vec<Pip>,
        cx: &mut Context<'_, Self>,
    ) {
        for pip in departed {
            self.data.release_follower(pip.follower);
            cx.defer(move |cx| remove(pip.window, cx));
        }
    }

    fn open_pip(
        &mut self,
        tab: TabId,
        cx: &mut Context<'_, Self>,
    ) {
        let follower = self.data.add_follower();
        let parts = self.pip_parts((tab, follower), cx);
        let options = pip_options(self.pane_area.spot, cx);
        let at = options
            .window_bounds
            .map(|bounds| bounds.get_bounds().origin);
        let opened = cx.open_window(options, |window, cx| {
            seat_above(window, at.unwrap_or_default());
            window.set_app_id(crate::shell::window::lifecycle::window_memory::APP_ID);
            #[cfg(target_os = "linux")]
            crate::system::adapters::desktop::window_activity::follow(window, cx);
            #[cfg(target_os = "linux")]
            crate::system::adapters::desktop::drop_relay::install(window, cx);
            cx.new(|cx| PipWindow::new(&parts, window, cx))
        });
        let seated = opened.and_then(|window| {
            let cover = window.update(cx, |view, _, cx| view.mount_layers(cx))?;
            Ok((window, cover))
        });
        let (window, cover) = match seated {
            Ok(seated) => seated,
            Err(error) => {
                tracing::error!(%error, "the picture-in-picture window did not open");
                self.data.release_follower(follower);
                self.state.apply_from_strip(vec![Command::DockTab { tab }]);
                return;
            },
        };
        let pip = seat_pip((window, cover), (parts, follower));
        self.pane_area.pips.0.insert(tab, pip);
        self.dress_pip(tab, cx);
    }

    fn pip_parts(
        &self,
        (tab, follower): (TabId, store::Follower),
        cx: &mut Context<'_, Self>,
    ) -> PipParts {
        let source: Rc<dyn PaneSource> = Rc::new(FloatingSource(Rc::clone(&self.source)));
        let clock = Rc::clone(&self.ports.layout_clock);
        let layout = cx.new(|_| LayoutView::with_clock(source, clock));
        let frozen = cx.new(|_| FrozenLayer::default());
        let stage = cx.new(|_| Stage::new(layout.clone(), frozen.clone()));
        let view: Rc<dyn sidebar::Source> = Rc::new(self.data.view(follower));
        let sink: Rc<dyn sidebar::Sink> = Rc::new(SidebarRequests {
            requests: self.requests.clone(),
            data: self.data.commands(follower),
            seat: Seat::Pinned(tab),
        });
        let wiring = (view, sink, stage.clone().into());
        let preferences = Preferences {
            side: self.sidebar.read(cx).preferences().side,
            ..Preferences::for_chat()
        };
        let shared = Rc::clone(&self.ports.layout_clock);
        let clock: Rc<dyn sidebarview::Clock> = Rc::new(move || shared.now());
        let sidebar = cx.new(|cx| Sidebar::new(wiring, (Scope::Chat, preferences, clock, cx)));
        PipParts {
            shell: cx.entity().downgrade(),
            tab,
            layout,
            frozen,
            stage,
            sidebar,
            backdrop: cx.new(|_| Backdrop::default()),
            focus: cx.focus_handle(),
        }
    }
}

fn remove(
    window: gpui::AnyWindowHandle,
    cx: &mut gpui::App,
) {
    let closed = window.update(cx, |_, window, _| window.remove_window());
    closed.unwrap_or_default();
}

fn seat_pip(
    (window, cover): (WindowHandle<PipWindow>, gpui::Entity<ui::Cover>),
    (parts, follower): (PipParts, store::Follower),
) -> Pip {
    Pip {
        window: window.into(),
        layout: parts.layout,
        sidebar: parts.sidebar,
        frozen: parts.frozen,
        backdrop: parts.backdrop,
        focus: parts.focus,
        cover,
        follower,
        placement: None,
        width: 0.0,
        corner: None,
        ground: None,
    }
}

#[cfg(any(target_os = "linux", target_os = "macos"))]
fn seat_above(
    window: &Window,
    at: Point<Pixels>,
) {
    use raw_window_handle::HasWindowHandle;
    let device = at.scale(window.scale_factor());
    let at = (
        i32::from(gpui::DevicePixels::from(device.x)),
        i32::from(gpui::DevicePixels::from(device.y)),
    );
    let raised = HasWindowHandle::window_handle(window)
        .map_err(|error| error.to_string())
        .and_then(|handle| {
            platform::picture_in_picture(handle.as_raw(), at).map_err(|error| error.to_string())
        });
    if let Err(error) = raised {
        tracing::warn!(%error, "the picture-in-picture window does not stay above other windows");
    }
}

#[cfg(not(any(target_os = "linux", target_os = "macos")))]
fn seat_above(
    _: &Window,
    _: Point<Pixels>,
) {
}

#[cfg(test)]
mod tests {
    use gpui::{Entity, TestAppContext, VisualTestContext};
    use layout::{Command, TabId};

    use crate::shell::shell_view::ShellView;

    use crate::shell::shell_view::pips::test_support::{
        act_in, float, floating_count, listed, tabs, windows, with_two_tabs,
    };

    #[gpui::test]
    fn a_floated_tab_leaves_the_strip_for_a_window_of_its_own(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        assert_eq!(listed(&mut opened), 2, "both in the strip");
        let before = windows(&mut opened);
        let _pip = float(&mut opened, tab);
        assert_eq!(windows(&mut opened), before + 1, "a window of its own");
        assert_eq!(floating_count(&opened), 1, "floating");
        assert_eq!(
            listed(&mut opened),
            1,
            "the strip lists only the docked tab"
        );
    }

    const CASES: &[bool] = &[false, true];

    fn close_in(
        window: &mut VisualTestContext,
        shell: &Entity<ShellView>,
        tab: TabId,
    ) {
        act_in(shell, window, |shell, _, cx| {
            shell.state.apply(vec![Command::CloseTab { tab }]);
            shell.refresh(cx);
        });
    }

    #[gpui::test]
    fn a_floating_tab_closed_takes_its_window_along_from_either_window(cx: &mut TestAppContext) {
        for from_itself in CASES {
            let mut opened = with_two_tabs(cx);
            let tab = tabs(&opened)[0];
            let before = windows(&mut opened);
            let mut pip = float(&mut opened, tab);
            let shell = opened.shell.clone();
            let closer = match from_itself {
                true => &mut pip,
                false => &mut opened.window,
            };
            close_in(closer, &shell, tab);
            opened.window.run_until_parked();
            assert_eq!(
                windows(&mut opened),
                before,
                "closed from itself: {from_itself}"
            );
            assert_eq!(listed(&mut opened), 1, "the docked tab is left");
        }
    }
}
