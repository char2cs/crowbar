use std::io::Write as _;
use std::path::{Path, PathBuf};

use diagnostics::LogPaths;
use gpui::App;
use platform::Shell;

use crate::phone::boot::home::Home;
use crate::phone::boot::{look, places};
use crate::phone::link::inbox::Inbox;

const HOME: &str = "HOME";

pub(crate) fn run(shell: Shell) {
    let home = std::env::var_os(HOME).map_or_default(PathBuf::from);
    if let Err(error) = keep_a_log(&home) {
        let said = writeln!(std::io::stderr(), "Crowbar keeps no log: {error}");
        said.unwrap_or_default();
    }
    crate::phone::boot::gpui_log::hear();
    let inbox = Inbox::default();
    let app = gpui_platform::application().with_assets(ui::assets());
    app.on_open_urls(inbox.open_links());
    let home = Home {
        shell,
        inbox,
        directory: places::state_dir(&home),
    };
    app.run(move |cx| start(&home, cx));
}

fn start(
    home: &Home,
    cx: &mut App,
) {
    if let Err(error) = look::dress(cx) {
        tracing::error!(%error, "could not install the design system");
    }
    if let Err(error) = home.open(cx) {
        tracing::error!(%error, "could not open the window");
    }
}

fn keep_a_log(home: &Path) -> Result<(), diagnostics::Error> {
    let log = LogPaths::in_data_dir(&places::state_dir(home));
    diagnostics::start(&log, env!("CARGO_PKG_VERSION"))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_home_that_cannot_be_written_is_said() {
        assert!(keep_a_log(Path::new("/dev/null")).is_err());
    }
}
