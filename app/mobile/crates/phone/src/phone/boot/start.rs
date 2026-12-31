use std::io::Write as _;
use std::path::{Path, PathBuf};
use std::rc::Rc;
use std::sync::Arc;

use diagnostics::LogPaths;
use gpui::{App, AppContext as _, Entity, Window, WindowOptions};
use platform::Shell;
use store::SystemFonts;
use transport::{CachedTokenStore, HostRegistry, OsKeychain, TokenStore};
use ui::{Theme, font};

use crate::phone::boot::{look, places, repairs, status_bar};
use crate::phone::cover::Cover;
use crate::phone::link::connection::Connection;
use crate::phone::link::error::Result;
use crate::phone::link::inbox::Inbox;
use crate::phone::route::adapters::disk_keeper::DiskKeeper;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::ports::Ports;
use crate::phone::swift::ear::Ear;
use crate::phone::swift::said::problem::problem;
use crate::phone::swift::shell_voice::ShellVoice;
use crate::phone::swift::voice::Voice;

const NOT_STARTED: &str = "Crowbar could not start";
const HOME: &str = "HOME";
const HOSTS_FILE: &str = "hosts.json";
const ROUTE_FILE: &str = "route.json";

pub(crate) fn run(shell: Shell) {
    let home = std::env::var_os(HOME).map_or_default(PathBuf::from);
    if let Err(error) = keep_a_log(&home) {
        let said = writeln!(std::io::stderr(), "Crowbar keeps no log: {error}");
        said.unwrap_or_default();
    }
    let inbox = Inbox::default();
    let app = gpui_platform::application().with_assets(ui::assets());
    app.on_open_urls(inbox.open_links());
    app.run(move |cx| start((&shell, &inbox), &places::state_dir(&home), cx));
}

fn start(
    (shell, inbox): (&Shell, &Inbox),
    directory: &Path,
    cx: &mut App,
) {
    if let Err(error) = look::dress(cx) {
        tracing::error!(%error, "could not install the design system");
    }
    if let Err(error) = open_the_window((shell, inbox), directory, cx) {
        tracing::error!(%error, "could not open the window");
    }
}

fn keep_a_log(home: &Path) -> std::result::Result<(), diagnostics::Error> {
    let log = LogPaths::in_data_dir(&places::state_dir(home));
    diagnostics::start(&log, env!("CARGO_PKG_VERSION"))
}

fn connect(
    directory: &Path,
    ends: (&Inbox, SystemFonts),
) -> Result<Connection> {
    let registry = Arc::new(HostRegistry::open(directory.join(HOSTS_FILE))?);
    let tokens: Arc<dyn TokenStore> = Arc::new(CachedTokenStore::new(OsKeychain::phone()));
    Connection::start(directory, (&registry, &tokens), ends)
}

fn open_the_window(
    (shell, inbox): (&Shell, &Inbox),
    directory: &Path,
    cx: &mut App,
) -> anyhow::Result<()> {
    let fonts = SystemFonts {
        all: font::CHOICES.map(str::to_owned).into(),
        monospace: vec![font::MONO_CHOICE.to_owned()],
    };
    let connection = match connect(directory, (inbox, fonts)) {
        Ok(connection) => Rc::new(connection),
        Err(error) => return stay_covered(shell, &error.to_string(), cx),
    };
    let path = directory.join(ROUTE_FILE);
    let ports = Ports {
        places: Rc::new(connection.places()),
        sink: Rc::new(connection.commands()),
        extensions: Rc::new(connection.extensions()),
        folders: Rc::new(connection.folders(inbox)),
        hosts: connection,
        keeper: Rc::new(DiskKeeper { path }),
        voice: Rc::new(voice(shell)),
        device: platform::device_name(),
    };
    let window = cx.open_window(WindowOptions::default(), |window, cx| {
        repairs::repair(window);
        phone_view((ports, inbox), window, cx)
    })?;
    let view = window.entity(cx)?;
    shell.listen(Ear {
        window: window.into(),
        view,
        app: cx.to_async(),
    });
    Ok(())
}

fn voice(shell: &Shell) -> impl Voice + 'static {
    let shell = shell.clone();
    ShellVoice {
        show: move |message: &str| shell.show(message),
        bar: status_bar::stand_on,
    }
}

fn stay_covered(
    shell: &Shell,
    reason: &str,
    cx: &mut App,
) -> anyhow::Result<()> {
    tracing::error!(reason, "the app has no hosts to show");
    cx.open_window(WindowOptions::default(), |window, cx| {
        repairs::repair(window);
        cx.new(|_| Cover::default())
    })?;
    let voice = voice(shell);
    voice.put_the_bar_on(Theme::app(cx).appearance());
    voice.say(&problem((NOT_STARTED, reason)));
    Ok(())
}

fn phone_view(
    (ports, inbox): (Ports, &Inbox),
    window: &mut Window,
    cx: &mut App,
) -> Entity<PhoneView> {
    cx.new(|cx| {
        let view = PhoneView::new(ports, window, cx);
        view.listen(inbox, window, cx);
        view
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_home_that_cannot_be_written_is_said() {
        assert!(keep_a_log(Path::new("/dev/null")).is_err());
    }
}
