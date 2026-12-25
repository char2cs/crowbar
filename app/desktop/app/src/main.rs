mod daemon;
mod error;
mod panes;
mod shell;
mod system;

use std::path::{Path, PathBuf};
use std::rc::Rc;
use std::sync::Arc;
use store::extensions::HostExtensionSet;

use diagnostics::LogPaths;
use gpui::{App, AppContext as _, Entity, Window};
use panehost::{PaneHost, PaneTables};

use crate::daemon::daemon_link::DaemonLink;
use crate::panes::surface::editor::document::editor_panes::DRAFTS_FILE;
use crate::panes::surface::kinds::extension::extension_digests::ExtensionDigests;
use crate::panes::surface::kinds::host::desktop_reports::DesktopReports;
use crate::panes::surface::kinds::host::host_builder::build_host;
use crate::panes::surface::kinds::host::host_inputs::HostInputs;
use crate::shell::inbox::signal::data_signal;
use crate::shell::ports::Ports;
use crate::shell::ports::device::clock::Clock as _;
use crate::shell::shell_state::ShellState;
use crate::shell::shell_state::session::active_space;
use crate::shell::shell_state::session::persistence::disk::layout_store::LayoutStore;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::part::shell_parts::ShellParts;
use crate::shell::window::frame::window_corners;
use crate::shell::window::frame::window_vibrancy;
use crate::shell::window::lifecycle::app_menu;
use crate::shell::window::lifecycle::desktop_follower;
use crate::shell::window::lifecycle::home_refusal::HomeRefusal;
use crate::shell::window::lifecycle::quitting;
use crate::shell::window::lifecycle::window_memory::WindowMemory;
#[cfg(not(feature = "automation"))]
use crate::system::adapters::desktop::system_clock::SystemClock;
use crate::system::adapters::desktop::system_haptics::SystemHaptics;
use crate::system::adapters::desktop::termination_signals::termination_signals;
use crate::system::adapters::storage::disk_files::DiskFiles;
use crate::system::adapters::storage::disk_preferences::DiskPreferences;
use crate::system::adapters::storage::instance_lock::InstanceLock;
use crate::system::app_options::AppOptions;
#[cfg(feature = "automation")]
use crate::system::automation::DrivenClock;

fn quit_after(
    cx: &mut App,
    error: &dyn std::fmt::Display,
    what: &str,
) {
    tracing::error!(%error, "{what}");
    cx.quit();
}

fn remember_close(
    memory: &WindowMemory,
    window: &Window,
    cx: &App,
    view: &Entity<ShellView>,
) {
    let guard = view.downgrade();
    memory.remember_on_close(window, cx, move |_, cx| {
        guard
            .update(cx, ShellView::allow_window_close)
            .unwrap_or(true)
    });
}

fn follow_quit(
    cx: &App,
    link: Rc<DaemonLink>,
) {
    let terminations = link.terminations();
    quitting::stop_on_quit(cx, move || link.shutdown());
    quitting::quit_when_asked(cx, terminations, app_menu::quit_on_signal);
}

#[cfg(feature = "automation")]
type RunClock = DrivenClock;
#[cfg(not(feature = "automation"))]
type RunClock = SystemClock;

#[cfg(feature = "automation")]
fn start_driver(
    cx: &mut App,
    options: &AppOptions,
    clock: Arc<DrivenClock>,
) {
    let Some(window) = cx.windows().into_iter().next() else {
        return quit_after(cx, &"no window to drive", "could not start the driver");
    };
    let socket = system::automation::socket_path(
        &options.state_dir(),
        std::env::var("CROWBAR_DRIVER_SOCKET").ok(),
    );
    if let Err(error) = system::automation::install(cx, (window, clock), &socket) {
        quit_after(cx, &error, "could not open the driver socket");
    }
}

fn start(
    cx: &mut App,
    (options, parts): (&AppOptions, ShellParts),
) {
    follow_quit(cx, Rc::clone(&parts.link));
    if let Err(error) = ui::init(cx) {
        return quit_after(cx, &error, "could not install the design system");
    }
    editorview::init(cx);
    cx.bind_keys(settingsview::bindings());
    window_vibrancy::install(window_vibrancy::of_platform(), cx);
    system::native::install(parts.state.host(), cx);
    #[cfg(any(target_os = "linux", target_os = "macos"))]
    system::native::float::install(cx);
    #[cfg(target_os = "linux")]
    system::adapters::storage::key_places::install(cx);
    let memory = WindowMemory::new(&options.state_dir().join("window.json"));
    let window_options = memory.options(cx);
    let opened = cx.open_window(window_options, |window, cx| {
        window.set_app_id(shell::window::lifecycle::window_memory::APP_ID);
        #[cfg(target_os = "linux")]
        system::adapters::desktop::window_activity::follow(window, cx);
        #[cfg(target_os = "linux")]
        system::adapters::desktop::drop_relay::install(window, cx);
        let view = cx.new(|cx| ShellView::new(parts, window, cx));
        view.update(cx, |_, cx| window_vibrancy::follow(window, cx));
        remember_close(&memory, window, cx, &view);
        view
    });
    match opened {
        Ok(window) => {
            quitting::quit_with_window(cx, window.window_id(), |cx| cx.quit());
            app_menu::install(cx, window);
        },
        Err(error) => return quit_after(cx, &error, "could not open the window"),
    }
    cx.activate(true);
}

fn layout_clock(clock: &Arc<RunClock>) -> Rc<dyn layoutview::Clock> {
    let clock = Arc::clone(clock);
    Rc::new(move || clock.instant())
}

fn system_ports(
    preferences_path: PathBuf,
    (clock, extensions): (Arc<RunClock>, Arc<HostExtensionSet>),
) -> Ports {
    let drafts = preferences_path.with_file_name(DRAFTS_FILE);
    let preferences = DiskPreferences {
        path: preferences_path,
    };
    Ports {
        layout_clock: layout_clock(&clock),
        extensions,
        clock,
        bytes: Arc::new(DiskFiles::default()),
        preferences: Arc::new(preferences),
        haptics: Rc::new(SystemHaptics::default()),
        quit: Rc::new(App::quit),
        drafts: Rc::new(move || Box::new(editor::DiskDraftFile::at(drafts.clone()))),
        documents: Rc::new(|data| Rc::new(data.documents())),
    }
}

fn shell_parts(
    options: &AppOptions,
    (link, host): (Rc<DaemonLink>, PaneHost),
    clock: Arc<RunClock>,
) -> anyhow::Result<ShellParts> {
    let store = LayoutStore::on_disk(options.state_dir().join("layout.json"));
    let (requests, queue) = async_channel::unbounded();
    let (data, data_queued) = data_signal::start_data(&link, &link.handle(), &requests);
    let state = ShellState::new(host, store, active_space::of_store(&data))?;
    let preferences_path = options.state_dir().join("sidebar.json");
    let extensions = link.desk().extensions;
    Ok(ShellParts {
        state,
        link,
        ports: system_ports(preferences_path.clone(), (clock, extensions)),
        preferences_path,
        data,
        data_queued,
        requests,
        queue,
    })
}

fn claim_home(options: &AppOptions) -> anyhow::Result<Option<InstanceLock>> {
    supervisor::private_dir(&options.home)?;
    diagnostics::start(
        &LogPaths::in_data_dir(&options.state_dir()),
        env!("CARGO_PKG_VERSION"),
    )?;
    Ok(InstanceLock::take(&options.state_dir())?)
}

fn main() -> anyhow::Result<()> {
    #[cfg(target_os = "linux")]
    platform::force_x11();
    window_corners::draw_continuous();
    let options = AppOptions::from_env(|key| std::env::var(key).ok());
    let _instance = match claim_home(&options) {
        Ok(Some(instance)) => instance,
        Ok(None) => {
            HomeRefusal::show(HomeRefusal::already_running(&options.home));
            return Ok(());
        },
        Err(error) => {
            HomeRefusal::show(HomeRefusal::report(&options.home, &error));
            return Err(error);
        },
    };
    run(options)
}

fn run(options: AppOptions) -> anyhow::Result<()> {
    let link = Rc::new(DaemonLink::start(&options, termination_signals)?);
    let (caret, caret_changes) = desktop_follower::channel();
    let (motion, motion_changes) = desktop_follower::channel();
    let reports = DesktopReports { caret, motion };
    let clock = Arc::new(RunClock::default());
    let tables = PaneTables::default();
    let digests = ExtensionDigests::new(link.desk().extensions, link.handle(), &tables);
    let inputs = HostInputs {
        transport: link.transport(),
        reports,
        tables,
        digests,
    };
    let host = build_host(&options, inputs, Path::is_file)?;
    let parts = shell_parts(&options, (link, host), Arc::clone(&clock))?;
    gpui_platform::application()
        .with_assets(ui::assets())
        .run(move |cx: &mut App| {
            desktop_follower::follow(caret_changes, desktop_follower::ui_blink, cx);
            desktop_follower::follow(motion_changes, desktop_follower::ui_motion, cx);
            start(cx, (&options, parts));
            #[cfg(feature = "automation")]
            start_driver(cx, &options, clock);
        });
    Ok(())
}
