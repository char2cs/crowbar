use std::path::PathBuf;
use std::rc::Rc;
use std::sync::Arc;
use std::sync::atomic::AtomicBool;

use gpui::{
    App, Context, Div, Entity, FocusHandle, InteractiveElement, IntoElement, MouseButton,
    ParentElement, Render, Styled, Subscription, Window, div,
};
use keymap::Keymap;
use layoutview::{ChromeContext, LayoutView};
use panehost::{Overlays, PaneWindow};
use sidebarview::Sidebar;
use store::SettingsAdapter;
use ui::{Theme, ToastQueue};
use viewtabs::{SidebarState, TabBar};

pub(crate) mod assembly;
mod browser;
mod commands;
mod editing;
mod events;
mod pips;
mod settings;
mod sidebar;
mod spaces;
mod swipe;
mod terminals;
#[cfg(test)]
mod test_support;

use crate::shell::shell_view::assembly::pane_area::PaneArea;
use crate::shell::shell_view::assembly::watches::Watches;
use crate::shell::shell_view::events::first_run::first_run_state::FirstRunState;

use crate::daemon::daemon_link::DaemonLink;
use crate::panes::content::holes::overlays;
use crate::panes::content::shell_pane_source::ShellPaneSource;
use crate::panes::tracking::focused_chat::focused_chat;
use crate::shell::inbox::shell_request::ShellRequest;
use crate::shell::ports::Ports;
use crate::shell::shell_state::ShellState;
use crate::shell::shell_state::host::seat::Seat;
use crate::shell::shell_view::assembly::shell_parts::ShellParts;
use crate::shell::shell_view::spaces::followed::Followed;
use crate::shell::shell_view::spaces::theme_memory::ThemeMemory;
use crate::shell::shell_view::spaces::theme_popover::ThemePopover;
use crate::shell::window::traffic_lights;

use crate::panes::tracking::active_file;
use crate::panes::tracking::open_chats;
use crate::shell::dialogs::file_prompt;
use crate::shell::dialogs::name_prompt;
use crate::shell::dialogs::new_thread_modal::NewThreadModal;
use crate::shell::dialogs::unsaved::close_queue::CloseQueue;
use crate::shell::shell_view::assembly::children::build_children;
use crate::shell::shell_view::assembly::tab_inputs::TabInputs;
use crate::shell::window::backdrop::Backdrop;
use crate::shell::window::chrome;
use crate::shell::window::readout::readout_state;

pub(crate) struct ShellView {
    state: ShellState,
    link: Rc<DaemonLink>,
    preferences_path: PathBuf,
    sidebar: Entity<Sidebar>,
    tabs: Entity<TabBar>,
    tab_inputs: Option<TabInputs>,
    layout: Entity<LayoutView>,
    backdrop: Entity<Backdrop>,
    startup: Entity<startup::View>,
    branch_import: Option<Entity<branchimport::View>>,
    remote_folders: Option<Entity<folderpicker::View>>,
    folder_import: Option<Entity<folderimport::View>>,
    file_prompt: Option<(Seat, Entity<file_prompt::FilePrompt>)>,
    name_prompt: Option<(protocol::PaneId, Entity<name_prompt::NamePrompt>)>,
    new_thread: Option<(Entity<NewThreadModal>, Subscription)>,
    pairing: Option<Entity<pairing::View>>,
    device_offer: Option<Entity<pairing::OfferView>>,
    first_run: FirstRunState,
    closes: CloseQueue,
    theme_popover: Option<ThemePopover>,
    theme_memory: ThemeMemory,
    followed: Followed,
    source: Rc<ShellPaneSource>,
    focus: FocusHandle,
    keymap: Keymap,
    watches: Watches,
    requests: async_channel::Sender<ShellRequest>,
    data: Rc<store::Store>,
    data_queued: Arc<AtomicBool>,
    settings_backend: Option<SettingsAdapter>,
    pane_area: PaneArea,
    ports: Ports,
    readout: readout_state::ReadoutState,
    notices: Entity<ToastQueue>,
    backend: crate::daemon::backend::BackendWatch,
    subscriptions: Vec<Subscription>,
}

impl ShellView {
    pub(crate) fn new(
        parts: ShellParts,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let (requests, queue) = (parts.requests.clone(), parts.queue.clone());
        let mut built = build_children(&parts, &requests, window, cx);
        built.subscriptions = Self::subscribe_children(&built, window, cx);
        let resync = cx.observe_in(&built.pane_area.cover, window, |this, _, window, cx| {
            this.close_theme_popover_under_a_modal(window, cx);
            this.check_swipe(cx);
            this.sync(cx);
        });
        built.subscriptions.push(resync);
        let regate = cx.observe(&built.startup, Self::follow_gate);
        built.subscriptions.push(regate);
        let mut view = Self::assemble(parts, built, requests, cx.focus_handle());
        view.begin(queue, window, cx);
        view
    }

    fn assemble(
        parts: ShellParts,
        built: assembly::built::Built,
        requests: async_channel::Sender<ShellRequest>,
        focus: FocusHandle,
    ) -> Self {
        Self {
            state: parts.state,
            link: parts.link,
            preferences_path: parts.preferences_path,
            sidebar: built.sidebar,
            tabs: built.tabs,
            tab_inputs: None,
            layout: built.layout,
            backdrop: built.backdrop,
            source: built.source,
            startup: built.startup,
            branch_import: None,
            remote_folders: None,
            folder_import: None,
            file_prompt: None,
            name_prompt: None,
            new_thread: None,
            pairing: None,
            device_offer: None,
            first_run: FirstRunState::default(),
            closes: CloseQueue::default(),
            theme_popover: None,
            theme_memory: ThemeMemory::default(),
            followed: Followed::default(),
            focus,
            keymap: Keymap::defaults(),
            watches: Watches::default(),
            requests,
            data: built.data,
            data_queued: built.data_queued,
            settings_backend: built.settings_backend,
            readout: readout_state::ReadoutState::new(Arc::clone(&parts.ports.clock)),
            ports: parts.ports,
            notices: built.notices,
            backend: events::backend::watching(built.workspace),
            pane_area: built.pane_area,
            subscriptions: built.subscriptions,
        }
    }

    fn begin(
        &mut self,
        queue: async_channel::Receiver<ShellRequest>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        window.focus(&self.focus, cx);
        self.announce_start(cx);
        self.feed_known_phases(window, cx);
        self.spawn_tasks(queue, cx);
        self.listen_for_swipes(window, cx);
        self.attach_agent_peer();
        self.watch_keymap();
        self.refresh(cx);
        self.forward_bindings(window, cx);
        self.watch_appearance(cx);
        self.follow_system_appearance(window.appearance(), cx);
        self.watch_pane_settings();
        self.answer_sidebar_menu(cx);
        self.flush_settings_on_quit(cx);
        self.update_landing(cx);
    }

    fn modal_open(
        &self,
        cx: &App,
    ) -> bool {
        self.new_thread.is_some() || self.other_modal_open(cx)
    }

    fn chrome(
        &self,
        cx: &Context<'_, Self>,
    ) -> (ChromeContext, SidebarState) {
        chrome::of(&self.sidebar.read(cx).preferences())
    }

    fn refresh(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.drop_stale_new_thread(cx);
        self.pane_area.composer = self.seat_composer();
        self.follow_focused_space(cx);
        let layout = self.state.layout();
        let space = self.state.space();
        let focused = self.state.showing().and_then(layout::Tab::focused);
        self.source.native().follow((layout, focused), &self.keymap);
        let tab = layout.showing(&space).cloned();
        self.data.follow(
            store::Follower::MAIN,
            focused_chat(layout, &space).as_deref(),
        );
        self.data.watch_chats(open_chats::tab_chats(layout));
        let active = active_file::active_file(layout, &space);
        self.sidebar.update(cx, |sidebar, cx| {
            sidebar.set_active_file(active, cx);
        });
        let departed = self.follow_floating(cx);
        self.push_tabs(cx);
        let (chrome, sidebar_state) = self.chrome(cx);
        let empty = self.empty_stage();
        self.tabs
            .update(cx, |bar, cx| bar.set_sidebar(sidebar_state, cx));
        self.layout.update(cx, |view, cx| {
            view.set_empty_stage(empty, cx);
            view.set_chrome(chrome, cx);
            view.set_tab(tab, cx);
        });
        self.announce_evictions(cx);
        self.drop_toasts_of_closed_panes(cx);
        self.sync(cx);
        self.settle_floating(departed, cx);
        self.check_swipe(cx);
        self.state.publish_tabs();
        cx.notify();
    }

    fn sync(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((parent, area)) = self.pane_area.placement else {
            return;
        };
        let visible = self.shown_panes(area, cx);
        self.state
            .set_theme(Theme::in_window(self.pane_area.window.window_id(), cx));
        let handle = self.layout.read(cx).handle_hole(cx);
        let overlays = Overlays {
            spared: self.spared_pane(cx),
            ..overlays(self.pane_area.cover.read(cx), handle, area)
        };
        let main = PaneWindow::new(parent, visible).with_overlays(overlays);
        let floating = self.floating_windows(cx);
        let outcome = self.state.sync((main, floating), self.source.native());
        self.show_frozen(cx);
        self.apply_outcome(outcome, cx);
    }
}

fn layer<V: Render>(view: Option<&Entity<V>>) -> Option<Div> {
    view.map(|view| div().absolute().inset_0().child(view.clone()))
}

impl Render for ShellView {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.readout.paint();
        let header = self.sidebar.read(cx).header_shift(window, cx);
        traffic_lights::follow(window, cx, header);
        let gated = self.gated(cx);
        let arrived = self.first_run.shell_alpha(window, cx);
        let sidebar = (!gated).then(|| {
            div()
                .size_full()
                .opacity(arrived)
                .debug_selector(|| "shell-sidebar".into())
                .child(self.sidebar.clone())
        });
        div()
            .size_full()
            .text_color(Theme::of(window, cx).ink())
            .track_focus(&self.focus)
            .on_key_down(cx.listener(Self::on_key_down))
            .capture_any_mouse_down(cx.listener(Self::on_shell_pressed))
            .on_mouse_up(MouseButton::Left, cx.listener(Self::on_shell_released))
            .on_mouse_up(MouseButton::Right, cx.listener(Self::on_shell_released))
            .relative()
            .child(self.backdrop.clone())
            .child(ui::hear())
            .children(gated.then(|| self.pane_area.frozen.clone()))
            .children(sidebar)
            .children(self.theme_popover_layer(cx))
            .children(self.floating(Seat::Main, cx))
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, TestAppContext};

    pub(super) use super::test_support::rig::{
        Opened, PLACED, SPACE, open_shell, open_shell_over, open_shell_unsettled,
        open_started_shell, own_keyboard_by_page, page_focuses, pictured, placed, ready,
        register_chat, shell_rig, start,
    };
    use super::*;

    struct Probe;

    impl Render for Probe {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div()
        }
    }

    #[gpui::test]
    fn an_open_overlay_gets_a_full_window_layer_and_a_closed_one_none(cx: &mut TestAppContext) {
        let open = cx.new(|_| Probe);
        assert!(layer(Some(&open)).is_some(), "open");
        assert!(layer::<Probe>(None).is_none(), "closed");
    }

    #[gpui::test]
    fn a_layer_is_pinned_to_every_window_edge_because_a_percent_size_collapses_in_the_live_window(
        cx: &mut TestAppContext
    ) {
        let open = cx.new(|_| Probe);
        let mut shown = layer(Some(&open)).expect("an open overlay has a layer");
        let inset = &shown.style().inset;
        let pinned = [inset.top, inset.left, inset.right, inset.bottom]
            .iter()
            .all(|edge| *edge == Some(gpui::px(0.0).into()));
        assert!(pinned, "{inset:?}");
    }

    fn click(
        opened: &mut Opened,
        at: gpui::Point<gpui::Pixels>,
    ) {
        opened.window.simulate_click(at, gpui::Modifiers::none());
        opened.window.run_until_parked();
    }

    fn click_control(
        opened: &mut Opened,
        control: &'static str,
    ) {
        let bounds = opened.window.debug_bounds(control).expect(control);
        click(opened, bounds.center());
    }

    fn popover_open(opened: &mut Opened) -> bool {
        !ui::testing::covered(&mut opened.window).1.is_empty()
    }

    fn open_popover(cx: &mut TestAppContext) -> Opened {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&["p1"]);
            shell.data.sync_projects();
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        click_control(&mut opened, "space-button");
        click_control(&mut opened, "overview-new");
        let icon = opened
            .window
            .debug_bounds("space-draft-icon")
            .expect("the new space's icon");
        opened
            .window
            .simulate_click(icon.center(), gpui::Modifiers::none());
        assert!(popover_open(&mut opened), "open");
        opened
    }

    #[gpui::test]
    fn a_press_on_a_page_closes_a_popover_and_the_page_takes_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = open_popover(cx);
        own_keyboard_by_page(&mut opened);
        let before = page_focuses(&opened.mock);
        let pane = opened.pane.clone();
        let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
        let pressed = panehost::IpcMessage { pane, text };
        let shell = opened.shell.clone();
        opened.window.update(|window, cx| {
            shell.update(cx, |shell, cx| shell.on_ipc(pressed, window, cx));
        });
        opened.window.run_until_parked();
        assert!(!popover_open(&mut opened), "closed");
        assert!(
            page_focuses(&opened.mock) > before,
            "the page has the keyboard"
        );
    }

    #[gpui::test]
    fn a_prompt_closed_with_escape_gives_the_keyboard_back_to_the_page(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        let pane = opened.pane.clone();
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.ask_rename((&pane, "Chat"), window, cx);
            });
        opened.window.run_until_parked();
        own_keyboard_by_page(&mut opened);
        let before = page_focuses(&opened.mock);
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert!(
            page_focuses(&opened.mock) > before,
            "the page that owns the keyboard has it again"
        );
    }
}
