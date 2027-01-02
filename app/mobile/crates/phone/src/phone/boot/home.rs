use std::path::{Path, PathBuf};
use std::rc::Rc;
use std::sync::Arc;

use codeview::Parts;
use gpui::{AnyWindowHandle, App, AppContext as _, Context, Window, WindowOptions};
use panehost::PaneHost;
use platform::Shell;
use store::SystemFonts;
use transport::{CachedTokenStore, HostRegistry, OsKeychain, TokenStore};
use ui::{Theme, ToastPlacement, ToastQueue, font};
use webview::ParentWindow;

use crate::phone::boot::device_model::name_of;
use crate::phone::boot::{look, places, repairs, status_bar};
use crate::phone::cover::Cover;
use crate::phone::link::connection::Connection;
use crate::phone::link::error::Result;
use crate::phone::link::inbox::Inbox;
use crate::phone::panel::settings::settings_source::SettingsSource;
use crate::phone::route::adapters::disk_keeper::DiskKeeper;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::ports::Ports;
use crate::phone::swift::ear::Ear;
use crate::phone::swift::said::problem::problem;
use crate::phone::swift::shell_voice::ShellVoice;
use crate::phone::swift::voice::Voice;

const NOT_STARTED: &str = "Crowbar could not start";
const HOSTS_FILE: &str = "hosts.json";

pub(super) struct Home {
    pub(super) shell: Shell,
    pub(super) inbox: Inbox,
    pub(super) directory: PathBuf,
}

impl Home {
    pub(super) fn open(
        &self,
        cx: &mut App,
    ) -> anyhow::Result<()> {
        let opened = cx.open_window(WindowOptions::default(), |window, cx| {
            repairs::repair(window, cx);
            look::stand_in(window, cx);
            cx.new(|_| Cover::default())
        })?;
        let window = AnyWindowHandle::from(opened);
        voice(&self.shell).put_the_bar_on(Theme::app(cx).appearance());
        if let Err(error) = self.furnish(window, cx) {
            tracing::error!(%error, "the app has no hosts to show");
            voice(&self.shell).say(&problem((NOT_STARTED, &error.to_string())));
        }
        window.update(cx, |_, window, cx| repairs::lay_the_ground(window, cx))?;
        Ok(())
    }

    fn furnish(
        &self,
        window: AnyWindowHandle,
        cx: &mut App,
    ) -> anyhow::Result<()> {
        let connection = Rc::new(connect(&self.directory, &self.inbox)?);
        let ports = self.ports(&connection, cx);
        let packed = places::pages_dir(std::env::current_exe()?.as_path());
        let native = webview::Host::native;
        let pages = connection.page_host((&packed, &self.directory), native)?;
        let view = window.update(cx, |_, window, cx| -> anyhow::Result<_> {
            let parts = self.parts(&connection, pages, (window, cx))?;
            Ok(window.replace_root(cx, |window, cx| self.phone((ports, parts), window, cx)))
        })??;
        let app = cx.to_async();
        self.shell.listen(Ear { window, view, app });
        Ok(())
    }

    fn parts(
        &self,
        connection: &Connection,
        pages: PaneHost,
        (window, cx): (&Window, &mut App),
    ) -> anyhow::Result<Parts> {
        let parent = ParentWindow::from_window(window)?;
        let toasts = cx.new(|_| ToastQueue::new(ToastPlacement::default()));
        Ok(connection.parts((pages, parent), &self.directory, toasts)?)
    }

    fn phone(
        &self,
        parts: (Ports, Parts),
        window: &mut Window,
        cx: &mut Context<'_, PhoneView>,
    ) -> PhoneView {
        let view = PhoneView::new(parts, window, cx);
        view.listen(&self.inbox, window, cx);
        view
    }

    fn ports(
        &self,
        connection: &Rc<Connection>,
        cx: &App,
    ) -> Ports {
        let directory = self.directory.clone();
        Ports {
            places: Rc::new(connection.places()),
            sink: Rc::new(connection.commands()),
            extensions: Rc::new(connection.extensions()),
            folders: Rc::new(connection.folders(&self.inbox)),
            hosts: Rc::clone(connection) as _,
            pages: Rc::clone(connection) as _,
            composing: Rc::clone(connection) as _,
            settings: SettingsSource::new(connection.settings(), cx.svg_renderer()),
            keeper: Rc::new(DiskKeeper { directory }),
            voice: Rc::new(voice(&self.shell)),
            device: name_of(&platform::device_machine(), platform::device_name),
            safe_area: Rc::new(|window| window.insets().safe_area),
        }
    }
}

fn connect(
    directory: &Path,
    inbox: &Inbox,
) -> Result<Connection> {
    let fonts = SystemFonts {
        all: font::CHOICES.map(str::to_owned).into(),
        monospace: vec![font::MONO_CHOICE.to_owned()],
    };
    let registry = Arc::new(HostRegistry::open(directory.join(HOSTS_FILE))?);
    let tokens: Arc<dyn TokenStore> = Arc::new(CachedTokenStore::new(OsKeychain::phone()));
    Connection::start(directory, (&registry, &tokens), (inbox, fonts))
}

fn voice(shell: &Shell) -> impl Voice + 'static {
    let shell = shell.clone();
    ShellVoice {
        show: move |message: &str| shell.show(message),
        bar: status_bar::stand_on,
        keyboard: platform::choose_keyboard,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn without_a_place_for_its_hosts_the_app_connects_to_nobody() {
        assert!(connect(Path::new("/dev/null"), &Inbox::default()).is_err());
    }
}
