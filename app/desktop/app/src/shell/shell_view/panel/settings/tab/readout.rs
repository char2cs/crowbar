use std::collections::BTreeSet;
use std::sync::Arc;
use std::time::Duration;

use gpui::{AppContext as _, AsyncApp, Context, WeakEntity};
use settings::{Key, Read as _};
use sidebar::{HostChoice as _, HostKind, PaneFocus as _};
use sidebarview::ReadoutRoom;

use crate::panes::surface::kinds::core::core_panes::TERMINAL;
use crate::shell::shell_view::ShellView;
use crate::shell::window::notice::readout::meter::readout_net::ReadoutNet;
use crate::shell::window::notice::readout::meter::reconnect_count::recount;
use crate::shell::window::notice::readout::view::readout_counts::ReadoutCounts;
use crate::shell::window::notice::readout::view::readout_dock::ReadoutDock;
use crate::shell::window::notice::readout::view::readout_lines::lines_of;
use crate::shell::window::notice::readout::view::readout_snapshot::ReadoutSnapshot;
use crate::shell::window::notice::readout::view::readout_state;
use crate::shell::window::notice::readout::view::readout_view::ReadoutView;

pub(crate) const BUILD_READOUT: &str = "buildReadout";
const SAMPLE_EVERY: Duration = Duration::from_secs(1);
const VERSION: &str = env!("CARGO_PKG_VERSION");

#[cfg(debug_assertions)]
const CHANNEL: &str = "dev ";
#[cfg(not(debug_assertions))]
const CHANNEL: &str = "";

fn build_text(channel: &str) -> String {
    format!("{channel}{VERSION}")
}

async fn keep_sampling(
    this: WeakEntity<ShellView>,
    mut cx: AsyncApp,
) {
    while sampled_after_a_beat(&this, &mut cx).await {}
}

async fn sampled_after_a_beat(
    this: &WeakEntity<ShellView>,
    cx: &mut AsyncApp,
) -> bool {
    cx.background_executor().timer(SAMPLE_EVERY).await;
    this.update(cx, ShellView::sample_readout).is_ok()
}

fn panes_of(tab: &layout::Tab) -> Vec<&layout::PaneInstance> {
    tab.pane_ids()
        .iter()
        .filter_map(|id| tab.pane(id))
        .collect()
}

impl ShellView {
    pub(crate) fn apply_readout(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self
            .settings_backend()
            .and_then(|backend| backend.get(&Key::new(BUILD_READOUT)))
            .and_then(|value| value.as_bool())
            .unwrap_or(false);
        if !shown {
            self.keep_readout_room(ReadoutRoom::Unused, cx);
            self.readout = readout_state::ReadoutState::new(Arc::clone(&self.ports.clock));
            cx.notify();
            return;
        }
        self.keep_readout_room(ReadoutRoom::Reserved, cx);
        if self.readout.view.is_some() {
            return;
        }
        self.readout.view = Some(cx.new(|_| ReadoutView::default()));
        self.readout.tick = Some(cx.spawn(async move |this, cx| {
            keep_sampling(this, cx.clone()).await;
        }));
        self.sample_readout(cx);
    }

    fn keep_readout_room(
        &self,
        room: ReadoutRoom,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.set_readout_room(room, cx));
    }

    fn sample_readout(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(view) = self.readout.view.clone() else {
            return;
        };
        let net = self.link_net();
        self.readout.reconnects = recount(self.readout.reconnects, (self.readout.net, net));
        self.readout.net = net;
        let snapshot = ReadoutSnapshot {
            build: build_text(CHANNEL),
            net,
            reconnects: self.readout.reconnects,
            frame: self.readout.clock.sample_stats(self.ports.clock.instant()),
            counts: self.readout_counts(),
        };
        let dock = ReadoutDock::of(&self.sidebar.read(cx).preferences());
        view.update(cx, |view, cx| view.show((lines_of(&snapshot), dock), cx));
    }

    fn link_net(&self) -> ReadoutNet {
        self.data
            .view(store::Follower::MAIN)
            .hosts()
            .iter()
            .find(|host| host.kind == HostKind::Local)
            .map_or(ReadoutNet::Idle, |host| ReadoutNet::of(host.state))
    }

    fn readout_counts(&self) -> ReadoutCounts {
        let layout = self.state.layout();
        let panes: Vec<&layout::PaneInstance> = layout.tabs().iter().flat_map(panes_of).collect();
        let terminals = panes
            .iter()
            .filter(|pane| pane.type_id.as_str() == TERMINAL)
            .count();
        let spaces: BTreeSet<String> = panes
            .iter()
            .filter_map(|pane| pane.params.get("threadId"))
            .filter_map(|chat| self.data.chat_project(chat))
            .collect();
        ReadoutCounts {
            terminals,
            agents: self.data.view(store::Follower::MAIN).running_agents().len(),
            spaces: spaces.len(),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{Value, Write as _};

    use super::*;
    use crate::shell::shell_view::test_support::{Opened, open_shell};

    fn store_readout(
        opened: &mut Opened,
        value: Value,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, _, _| {
            let backend = shell.settings_backend().expect("settings");
            let key = Key::new(BUILD_READOUT);
            backend.set(&key, value).expect("stored");
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn the_build_readout_sits_in_the_room_the_sidebar_keeps_for_it(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        for shown in [true, false] {
            store_readout(&mut opened, Value::Bool(shown));
            let room = opened.window.debug_bounds("sidebar-readout-room");
            let mut floating = ui::testing::newest_window(&mut opened.window);
            let readout = floating.debug_bounds("build-readout");
            let extent = |bounds: gpui::Bounds<gpui::Pixels>| (bounds.top(), bounds.bottom());
            assert_eq!(room.is_some(), shown, "room");
            assert_eq!(readout.map(extent), room.map(extent), "shown: {shown}");
        }
    }

    #[test]
    fn a_debug_build_is_marked_dev_and_a_release_build_shows_its_version_alone() {
        assert_eq!(build_text("dev "), format!("dev {VERSION}"));
        assert_eq!(build_text(""), VERSION);
    }
}
