mod click;
mod click_button;
mod click_coverage;
mod clipboard_error;
mod clipboard_set;
mod drag;
mod driven_clock;
mod driver;
mod frame;
mod input;
mod job;
mod menu;
mod mouse;
mod outcome;
mod page_answer;
mod page_key;
mod pane;
mod protocol;
mod reply;
mod request;
mod snapshot;
mod socket;

use std::io;
use std::path::{Path, PathBuf};
use std::sync::Arc;

use gpui::{AnyWindowHandle, App};

use crate::adapters::driver_socket;
pub(crate) use crate::automation::driven_clock::DrivenClock;
use crate::automation::driver::Driver;
pub(crate) use crate::automation::snapshot::{Cover, Modal, Sources};

const SOCKET_FILE: &str = "driver.sock";

pub(crate) fn install(
    cx: &mut App,
    (window, clock): (AnyWindowHandle, Arc<DrivenClock>),
    socket: &Path,
) -> io::Result<()> {
    let (jobs, queue) = async_channel::unbounded();
    Driver::new(window, clock).serve(queue, cx);
    driver_socket::listen(socket, move |stream| {
        socket::serve_client(stream, jobs.clone());
    })
}

pub(crate) fn socket_path(
    state_dir: &Path,
    configured: Option<String>,
) -> PathBuf {
    configured
        .filter(|path| !path.is_empty())
        .map_or_else(|| state_dir.join(SOCKET_FILE), PathBuf::from)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_socket_lives_in_the_state_dir_unless_configured() {
        let state = Path::new("/state");
        let cases = [
            (None, "/state/driver.sock"),
            (Some(String::new()), "/state/driver.sock"),
            (Some("/run/d.sock".to_owned()), "/run/d.sock"),
        ];
        for (configured, expected) in cases {
            assert_eq!(
                socket_path(state, configured.clone()),
                PathBuf::from(expected),
                "{configured:?}"
            );
        }
    }
}
