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
use panehost::Overlays;
use sidebarview::Sidebar;
use store::SettingsAdapter;
use ui::{Portal, Theme, ToastQueue, layer};
use viewtabs::{SidebarState, TabBar};

pub(crate) mod assembly;
mod browser;
mod commands;
mod editing;
mod events;
mod native_alert;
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
use crate::shell::dialogs::pane_modal::PaneModal;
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
    file_prompt: Option<Entity<file_prompt::FilePrompt>>,
    name_prompt: Option<(protocol::PaneId, Entity<name_prompt::NamePrompt>)>,
    new_thread: Option<(Entity<NewThreadModal>, Subscription)>,
    pane_modal: Option<(Entity<PaneModal>, Subscription)>,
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
    #[cfg(feature = "automation")]
    pub(crate) fn pane_host(&self) -> &panehost::PaneHost {
        self.state.host()
    }

    #[cfg(feature = "automation")]
    pub(crate) fn automation_is_native(
        &self,
        pane: &protocol::PaneId,
    ) -> bool {
        self.source.native().is_native(pane)
    }

    #[cfg(feature = "automation")]
    pub(crate) fn automation_sources(
        &self,
        cx: &App,
    ) -> crate::automation::Sources<'_> {
        crate::automation::Sources {
            state: &self.state,
            data: &self.data,
            sidebar: &self.sidebar,
            cover: self.automation_cover(cx),
            notices: &self.notices,
            modal: self.open_modal(cx),
            settings: self.open_settings(cx),
        }
    }

    #[cfg(feature = "automation")]
    fn open_settings(
        &self,
        cx: &App,
    ) -> Option<settingsview::Shown> {
        let pane = crate::panes::content::settings_panes::settings_of(
            self.state.layout(),
            &self.state.space(),
        )?;
        let view = self.source.native().settings().created(&pane)?;
        Some(view.read(cx).shown())
    }

    #[cfg(feature = "automation")]
    fn automation_cover(
        &self,
        cx: &App,
    ) -> Option<crate::automation::Cover> {
        use crate::automation::Cover;
        if self.startup.read(cx).covers() {
            return Some(Cover::Startup);
        }
        self.first_run.is_up().then_some(Cover::Onboarding)
    }

    #[cfg(feature = "automation")]
    fn open_modal(
        &self,
        cx: &App,
    ) -> Option<crate::automation::Modal> {
        let shown = |open: bool| open.then(Vec::new);
        let fields = [
            ("new-thread", shown(self.new_thread.is_some())),
            ("pane-modal", shown(self.pane_modal.is_some())),
            (
                "branch-import",
                self.branch_import
                    .as_ref()
                    .map(|view| view.read(cx).field_values(cx)),
            ),
            (
                "remote-folders",
                self.remote_folders
                    .as_ref()
                    .map(|view| view.read(cx).field_values()),
            ),
            (
                "folder-import",
                self.folder_import
                    .as_ref()
                    .map(|view| view.read(cx).field_values(cx)),
            ),
            ("file-prompt", shown(self.file_prompt.is_some())),
            (
                "name-prompt",
                self.name_prompt
                    .as_ref()
                    .map(|(_, prompt)| prompt.read(cx).field_values(cx)),
            ),
            (
                "pairing",
                self.pairing
                    .as_ref()
                    .map(|view| view.read(cx).field_values(cx)),
            ),
            ("device-offer", shown(self.device_offer.is_some())),
        ];
        fields.into_iter().find_map(|(name, values)| {
            values.map(|values| crate::automation::Modal::named(name, values))
        })
    }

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
            pane_modal: None,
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
        self.spawn_tasks(queue, window, cx);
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
        self.new_thread.is_some() || self.pane_modal.is_some() || self.other_modal_open(cx)
    }

    fn floating(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> Option<Portal> {
        let modal = self.modal_open(cx);
        let shown = modal || self.readout.view.is_some() || self.floats_toasts(cx);
        if !shown {
            return None;
        }
        let shell = cx.entity();
        let portal = Portal::cover("shell-layers", move |_, cx| shell.read(cx).layers(cx));
        let portal = portal.priority(layer::MODAL);
        if !modal {
            return Some(portal);
        }
        Some(portal.float(ui::Float::Modal))
    }

    fn layers(
        &self,
        cx: &App,
    ) -> Div {
        let gate = Some(&self.startup).filter(|gate| gate.read(cx).covers());
        div()
            .relative()
            .size_full()
            .children(gate.is_none().then(|| self.dialog_layers()))
            .children(layer(gate))
            .children(self.readout.view.clone().map(solid))
            .children(layer(self.backend.crash.as_ref().map(|(panel, _)| panel)))
            .children(self.floats_toasts(cx).then(|| self.notices.clone()))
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
        self.follow_pane_modal_title(cx);
        self.pane_area.composer = self.seat_composer();
        self.follow_focused_space(cx);
        let layout = self.state.layout();
        let space = self.state.space();
        self.source.native().follow((layout, &space), &self.keymap);
        let tab = layout.showing(&space).cloned();
        self.data
            .focus_chat(focused_chat(layout, &space).as_deref());
        self.data.watch_chats(open_chats::tab_chats(layout));
        let active = active_file::active_file(layout, &space);
        self.sidebar.update(cx, |sidebar, cx| {
            sidebar.set_active_file(active, cx);
        });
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
        self.state.set_theme(*Theme::of(cx));
        let handle = self.layout.read(cx).handle_hole(cx);
        let overlays = Overlays {
            spared: self.spared_pane(cx),
            ..overlays(self.pane_area.cover.read(cx), handle, area)
        };
        let outcome = self
            .state
            .sync(parent, (visible, self.source.native()), overlays);
        self.show_frozen(cx);
        self.apply_outcome(outcome, cx);
    }
}

fn solid(content: impl IntoElement) -> ui::Shaped {
    ui::Shaped::solid(content, gpui::px(0.0))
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
            .text_color(Theme::of(cx).ink())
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
            .children(self.floating(cx))
    }
}

#[cfg(test)]
pub(crate) mod tests {
    use crate::shell::ports::preferences_store::PreferencesStore as _;
    use gpui::{AppContext as _, TestAppContext};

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

    pub(crate) struct Opened {
        pub(crate) shell: Entity<ShellView>,
        pub(crate) window: gpui::VisualTestContext,
        pub(crate) mock: Rc<webview::MockPlatform>,
        pub(crate) pane: protocol::PaneId,
        preferences: Arc<crate::test_support::MemoryPreferences>,
        pub(super) space: Rc<crate::test_support::FakeSpace>,
        pub(super) quits: Rc<std::cell::Cell<usize>>,
        pub(super) drafts: crate::test_support::MemoryDraftFile,
        pub(super) streams: tokio::runtime::Runtime,
    }

    fn start(opened: &mut Opened) {
        ready(opened);
        opened.shell.update_in(&mut opened.window, |shell, _, cx| {
            shell.data.lose_projects_snapshot();
            shell.data.lose_projects_snapshot();
            shell.update_landing(cx);
        });
        opened.window.run_until_parked();
    }

    fn ready(opened: &mut Opened) {
        let gate = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.startup.clone());
        for input in [startup::Input::Restarted, startup::Input::Ready] {
            gate.update(&mut opened.window, |gate, cx| gate.apply(input, cx));
        }
        opened.window.run_until_parked();
    }

    pub(crate) fn open_shell(cx: &mut TestAppContext) -> Opened {
        let rig = shell_rig(cx);
        settled(window_over(rig, cx))
    }

    pub(super) fn open_shell_over(
        cx: &mut TestAppContext,
        documents: &Rc<crate::test_support::FakeDocuments>,
    ) -> Opened {
        let mut rig = shell_rig(cx);
        let documents = Rc::clone(documents);
        let source =
            move |_: &store::Store| -> crate::panes::editor::document_source::SharedSource {
                Rc::<crate::test_support::FakeDocuments>::clone(&documents)
            };
        rig.parts.ports.documents = Rc::new(source);
        placed(settled(window_over(rig, cx)))
    }

    fn settled(mut opened: Opened) -> Opened {
        start(&mut opened);
        opened
            .window
            .executor()
            .advance_clock(events::backend::SHOW_DELAY);
        opened.window.run_until_parked();
        opened
    }

    struct Rig {
        parts: ShellParts,
        mock: Rc<webview::MockPlatform>,
        pane: protocol::PaneId,
        preferences: Arc<crate::test_support::MemoryPreferences>,
        space: Rc<crate::test_support::FakeSpace>,
        quits: Rc<std::cell::Cell<usize>>,
        drafts: crate::test_support::MemoryDraftFile,
        streams: tokio::runtime::Runtime,
    }

    pub(super) const SPACE: &str = "p1";

    fn frozen_clock() -> Rc<dyn layoutview::Clock> {
        let now = std::time::Instant::now();
        Rc::new(move || now)
    }

    fn fake_ports(
        preferences: &Arc<crate::test_support::MemoryPreferences>,
        (quits, drafts): (
            &Rc<std::cell::Cell<usize>>,
            &crate::test_support::MemoryDraftFile,
        ),
    ) -> Ports {
        let file = drafts.clone();
        let counted = Rc::clone(quits);
        Ports {
            clock: Arc::new(crate::test_support::FixedClock::at(0)),
            bytes: Arc::new(crate::test_support::MemoryFiles::default()),
            preferences: Arc::<crate::test_support::MemoryPreferences>::clone(preferences),
            haptics: Rc::new(crate::test_support::RecordingHaptics::default()),
            quit: Rc::new(move |_| counted.set(counted.get() + 1)),
            drafts: Rc::new(move || Box::new(file.clone())),
            documents: Rc::new(|data| Rc::new(data.documents())),
            layout_clock: frozen_clock(),
        }
    }

    fn undriven() -> tokio::runtime::Runtime {
        let mut runtime = tokio::runtime::Builder::new_current_thread();
        runtime.enable_all().build().unwrap()
    }

    fn shell_rig(cx: &mut TestAppContext) -> Rig {
        cx.executor().allow_parking();
        cx.update(|cx| {
            ui::init(cx).expect("ui installs");
            ui::testing::open_float_windows(cx);
        });
        cx.update(editorview::init);
        let mut rig = crate::test_support::shell_rig();
        rig.space.select(SPACE);
        let pane = crate::test_support::synced_chat(&mut rig);
        let preferences = Arc::new(crate::test_support::MemoryPreferences::default());
        let quits = Rc::new(std::cell::Cell::new(0));
        let drafts = crate::test_support::MemoryDraftFile::default();
        let ports = fake_ports(&preferences, (&quits, &drafts));
        let link = Rc::new(crate::test_support::link_without_daemon());
        let (requests, queue) = async_channel::unbounded();
        let streams = undriven();
        let (data, data_queued) =
            crate::shell::inbox::data_signal::start_data(&link, streams.handle(), &requests);
        let parts = ShellParts {
            state: rig.shell,
            link,
            preferences_path: PathBuf::from("/state/sidebar.json"),
            ports,
            data,
            data_queued,
            requests,
            queue,
        };
        Rig {
            parts,
            mock: rig.mock,
            pane,
            preferences,
            space: rig.space,
            quits,
            drafts,
            streams,
        }
    }

    pub(super) fn open_shell_unsettled(cx: &mut TestAppContext) -> Opened {
        let rig = shell_rig(cx);
        window_over(rig, cx)
    }

    fn window_over(
        rig: Rig,
        cx: &mut TestAppContext,
    ) -> Opened {
        let Rig {
            parts,
            mock,
            pane,
            preferences,
            space,
            quits,
            drafts,
            streams,
        } = rig;
        let window = cx.add_window(move |window, cx| ShellView::new(parts, window, cx));
        let shell = window.entity(cx).expect("the shell view");
        let owner: gpui::AnyWindowHandle = window.into();
        let window = gpui::VisualTestContext::from_window(owner, cx);
        window.run_until_parked();
        Opened {
            shell,
            window,
            mock,
            pane,
            preferences,
            space,
            quits,
            drafts,
            streams,
        }
    }

    fn solid_fills_at(
        window: &mut Window,
        (x, y): (f32, f32),
    ) -> Vec<f32> {
        let scale = window.scale_factor();
        let at = gpui::point(gpui::px(x).scale(scale), gpui::px(y).scale(scale));
        window
            .painted_quads()
            .into_iter()
            .filter(|quad| {
                quad.bounds
                    .intersect(&quad.content_mask.bounds)
                    .contains(&at)
            })
            .filter_map(|quad| quad.background.as_solid())
            .map(|fill| fill.a)
            .filter(|alpha| *alpha > 0.0)
            .collect()
    }

    #[gpui::test]
    fn a_see_through_window_paints_nothing_solid_behind_its_sidebar_or_panes(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let see_through = Theme::default()
            .with_mode(ui::ThemeMode::Dark)
            .with_vibrancy(ui::Vibrancy::Translucent);
        opened.window.update(|_, cx| see_through.install(cx));
        opened
            .shell
            .update(&mut opened.window, ShellView::apply_space_theme);
        opened.window.run_until_parked();
        let [sidebar, pane] = opened.window.update(|window, _| {
            let size = window.viewport_size();
            let (width, height) = (f32::from(size.width), f32::from(size.height));
            [(4.0, height - 4.0), (width * 0.75, height / 2.0)].map(|at| solid_fills_at(window, at))
        });
        for fills in [sidebar, pane] {
            assert!(!fills.is_empty(), "a wash is there");
            assert!(fills.iter().all(|alpha| *alpha < 1.0), "{fills:?}");
        }
    }

    #[gpui::test]
    fn a_halt_known_before_the_window_opens_covers_its_first_frame(cx: &mut TestAppContext) {
        let parts = shell_rig(cx).parts;
        let (_, window) = cx.add_window_view(move |window, cx| ShellView::new(parts, window, cx));
        assert!(
            window.debug_bounds("startup-why").is_some(),
            "the launch failed before the window"
        );
    }

    #[gpui::test]
    fn the_sidebar_waits_behind_the_starting_screen_and_behind_first_run(cx: &mut TestAppContext) {
        let mut opened = open_shell_unsettled(cx);
        assert_eq!(opened.window.debug_bounds("shell-sidebar"), None, "gated");
        start(&mut opened);
        let sidebar = opened.window.debug_bounds("shell-sidebar");
        assert!(sidebar.is_some(), "started");
        opened.shell.update_in(&mut opened.window, |shell, _, cx| {
            shell.stage_first_run(cx);
        });
        opened.window.run_until_parked();
        assert_eq!(
            opened.window.debug_bounds("shell-sidebar"),
            None,
            "first run"
        );
    }

    #[gpui::test]
    fn the_logo_stays_over_a_ready_daemon_until_the_space_list_arrives(cx: &mut TestAppContext) {
        let mut opened = open_shell_unsettled(cx);
        ready(&mut opened);
        assert!(opened.window.debug_bounds("startup-logo").is_some(), "logo");
        assert_eq!(opened.window.debug_bounds("shell-sidebar"), None, "gated");
        opened.shell.update_in(&mut opened.window, |shell, _, cx| {
            shell.data.list_projects(&[SPACE]);
            shell.update_landing(cx);
        });
        opened.window.run_until_parked();
        assert_eq!(opened.window.debug_bounds("startup-logo"), None, "gone");
        assert!(opened.window.debug_bounds("shell-sidebar").is_some());
    }

    #[gpui::test]
    fn hiding_the_sidebar_is_kept_by_the_shells_own_preferences_store(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell
                    .sidebar
                    .update(cx, |sidebar, cx| sidebar.toggle(window, cx));
            });
        opened.window.run_until_parked();
        let kept = opened.preferences.load().unwrap().panel().visibility();
        assert_eq!(kept, ::sidebar::Visibility::Closed);
    }

    pub(super) fn pictured(opened: &mut Opened) {
        let shot = || webview::Snapshot::new((1, 1), vec![0, 0, 0, 255]);
        for view in opened.mock.live_views() {
            opened.mock.answer_capture(view, shot()).unwrap_or_default();
        }
        opened.window.run_until_parked();
        opened.window.update(|window, cx| {
            window.draw(cx).clear(cx);
            window.simulate_next_frame(cx);
        });
        opened.window.run_until_parked();
    }

    pub(super) fn page_focuses(mock: &webview::MockPlatform) -> usize {
        let focuses = |call: &&webview::Call| matches!(call, webview::Call::Focus { .. });
        mock.calls().iter().filter(focuses).count()
    }

    pub(super) const PLACED: webview::Bounds = webview::Bounds {
        x: 300.0,
        y: 40.0,
        width: 900.0,
        height: 700.0,
    };

    pub(super) fn register_chat(opened: &mut Opened) {
        let register = protocol::PaneFrame::Register {
            type_id: crate::panes::kinds::core_panes::chat_type()
                .unwrap_or_else(|error| panic!("{error}")),
            sdk: protocol::SDK_VERSION,
        };
        let text = protocol::encode(&register).unwrap_or_else(|error| panic!("{error}"));
        let pane = opened.pane.clone();
        let message = panehost::IpcMessage { pane, text };
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.state.handle_ipc(message)
        });
    }

    pub(super) fn open_started_shell(cx: &mut TestAppContext) -> Opened {
        placed(open_shell(cx))
    }

    pub(super) fn placed(mut opened: Opened) -> Opened {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            cx.notify();
        });
        opened.window.run_until_parked();
        opened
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

    pub(super) fn own_keyboard_by_page(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.apply(Vec::new());
            shell.sync(cx);
        });
        opened.window.update(|window, _| window.activate_window());
        opened.window.run_until_parked();
    }

    fn cuts(mock: &webview::MockPlatform) -> Vec<Option<webview::Bounds>> {
        let cut = |call: &webview::Call| match call {
            webview::Call::SetCutout { hole, .. } => Some(*hole),
            _ => None,
        };
        mock.calls().iter().filter_map(cut).collect()
    }

    #[gpui::test]
    fn hovering_a_split_pane_cuts_its_handle_out_of_the_web_view_under_it(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let pane = opened.pane.clone();
        let layout = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.layout.clone());
        let tab = layout
            .read_with(&opened.window, |view, _| view.shown_tab())
            .expect("a tab");
        let placement = layout::Placement {
            target: pane.clone(),
            edge: layout::Edge::Right,
        };
        let chat = "t2".into();
        let open = layoutview::LayoutEvent::OpenChat {
            chat,
            tab,
            placement,
        };
        layout.update(&mut opened.window, |_, cx| cx.emit(open));
        opened.window.run_until_parked();
        let before = cuts(&opened.mock).len();
        layout.update(&mut opened.window, |view, cx| view.page_entered(&pane, cx));
        opened.window.run_until_parked();
        let hole = cuts(&opened.mock).get(before).copied().flatten();
        assert!(
            hole.is_some(),
            "the handle's hole is cut from the page under it"
        );
        layout.update(&mut opened.window, |view, cx| view.page_left(&pane, cx));
        opened.window.run_until_parked();
        assert_eq!(cuts(&opened.mock).last(), Some(&None), "whole again");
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

    #[gpui::test]
    fn dragging_a_tab_along_the_strip_never_touches_the_web_views(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let window = &mut opened.window;
        let slot = window.debug_bounds("tab-slot-0").expect("slot").center();
        let (none, left) = (gpui::Modifiers::none(), MouseButton::Left);
        let off = |x: f32, y: f32| slot + gpui::point(gpui::px(x), gpui::px(y));
        window.simulate_mouse_down(slot, left, none);
        window.run_until_parked();
        let before = opened.mock.calls().len();
        for (x, y) in [(10.0, 0.0), (30.0, 4.0), (60.0, 12.0), (90.0, -8.0)] {
            window.simulate_mouse_move(off(x, y), left, none);
            window.run_until_parked();
        }
        assert!(window.debug_bounds("tab-ghost").is_some(), "held");
        let during = opened.mock.calls().split_off(before);
        assert!(during.is_empty(), "{during:?}");
    }

    #[gpui::test]
    fn carrying_a_tab_about_leaves_the_web_views_alone(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let window = &mut opened.window;
        let slot = window.debug_bounds("tab-slot-0").expect("slot").center();
        let (none, left) = (gpui::Modifiers::none(), MouseButton::Left);
        let to = |x: f32| gpui::point(gpui::px(x), gpui::px(300.0));
        window.simulate_mouse_down(slot, left, none);
        window.simulate_mouse_move(slot + gpui::point(gpui::px(8.0), gpui::px(0.0)), left, none);
        window.simulate_mouse_move(to(500.0), left, none);
        let covered = opened.mock.calls().len();
        for x in [520.0, 540.0, 560.0] {
            window.simulate_mouse_move(to(x), left, none);
        }
        let during = opened.mock.calls().split_off(covered);
        assert!(during.is_empty(), "{during:?}");
    }
}
