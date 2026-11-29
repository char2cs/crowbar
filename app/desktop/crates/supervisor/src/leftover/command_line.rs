use std::path::Path;

use rustix::process::Pid;

use crate::supervisor::monitoring::watchdog::adapters::proc_command_line;
use crate::supervisor::monitoring::watchdog::process_cpu::ps;

pub(super) async fn command_line(pid: Pid) -> Option<String> {
    let pid = u32::try_from(pid.as_raw_nonzero().get()).ok()?;
    if let Some(command) = proc_command_line(pid).await {
        return Some(command);
    }
    ps(&["-ww", "-o", "command=", "-p"], pid).await
}

pub(super) fn serves_for_an_app(
    command: &str,
    socket: &Path,
) -> bool {
    let spawned = format!(" serve --host unix://{}", socket.display());
    command.trim_end().ends_with(&spawned)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_command_an_app_spawns_for_this_socket_matches() {
        let socket = Path::new("/t/mine.sock");
        let cases = [
            ("/bin/crowbar-api serve --host unix:///t/mine.sock", true),
            ("/a b/crowbar-api serve --host unix:///t/mine.sock\n", true),
            ("/bin/crowbar-api serve --host unix:///t/other.sock", false),
            ("/bin/crowbar-api serve --host tcp://0.0.0.0:3737", false),
            ("crowbar-api serve --host unix:///t/mine.sock --more", false),
            ("crowbar-api serve", false),
        ];
        for (command, matched) in cases {
            assert_eq!(serves_for_an_app(command, socket), matched, "{command}");
        }
    }
}
