use std::io::Write as _;
use std::path::{Path, PathBuf};

use diagnostics::LogPaths;
use gpui::{App, AppContext as _, WindowOptions};
use platform::Shell;

use crate::phone::boot::cover::Cover;
use crate::phone::boot::{look, places, repairs};

const HOME: &str = "HOME";

pub(crate) fn run(_: Shell) {
    let home = std::env::var_os(HOME).map_or_default(PathBuf::from);
    if let Err(error) = keep_a_log(&home) {
        let said = writeln!(std::io::stderr(), "Crowbar keeps no log: {error}");
        said.unwrap_or_default();
    }
    gpui_platform::application()
        .with_assets(ui::assets())
        .run(start);
}

fn start(cx: &mut App) {
    if let Err(error) = look::dress(cx) {
        tracing::error!(%error, "could not install the design system");
    }
    if let Err(error) = open_the_window(cx) {
        tracing::error!(%error, "could not open the window");
    }
}

fn keep_a_log(home: &Path) -> Result<(), diagnostics::Error> {
    let log = LogPaths::in_data_dir(&places::state_dir(home));
    diagnostics::start(&log, env!("CARGO_PKG_VERSION"))
}

fn open_the_window(cx: &mut App) -> anyhow::Result<()> {
    cx.open_window(WindowOptions::default(), |window, cx| {
        repairs::repair(window);
        cx.new(|_| Cover::new(window))
    })?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_home_that_cannot_be_written_is_said() {
        assert!(keep_a_log(Path::new("/dev/null")).is_err());
    }
}
