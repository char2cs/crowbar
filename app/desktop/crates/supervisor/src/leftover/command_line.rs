use std::path::Path;

use rustix::process::Pid;

const REAPERS: [&str; 3] = ["init", "launchd", "systemd"];

use crate::supervisor::monitoring::watchdog::adapters::proc_command_line;
use crate::supervisor::monitoring::watchdog::process_cpu::ps;

pub(super) async fn command_line(pid: Pid) -> Option<String> {
    let pid = u32::try_from(pid.as_raw_nonzero().get()).ok()?;
    if let Some(command) = proc_command_line(pid).await {
        return Some(command);
    }
    ps(&["-ww", "-o", "command=", "-p"], pid).await
}

pub(super) async fn is_orphaned(pid: Pid) -> bool {
    let Some(parent) = parent_of(pid).await else {
        return false;
    };
    if parent.is_init() || parent == rustix::process::getpid() {
        return true;
    }
    let command = command_line(parent).await;
    command.is_some_and(|command| is_a_reaper(&command))
}

async fn parent_of(pid: Pid) -> Option<Pid> {
    let pid = u32::try_from(pid.as_raw_nonzero().get()).ok()?;
    let parent = ps(&["-o", "ppid=", "-p"], pid).await?;
    parent.trim().parse().ok().and_then(Pid::from_raw)
}

fn is_a_reaper(command: &str) -> bool {
    let program = command.split_whitespace().next();
    let name = program.and_then(|program| Path::new(program).file_name());
    name.is_some_and(|name| REAPERS.iter().any(|reaper| name == *reaper))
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
    fn only_init_and_the_session_managers_adopt_orphans() {
        let cases = [
            ("/sbin/launchd", true),
            ("/usr/lib/systemd/systemd --user", true),
            ("/sbin/init splash", true),
            ("/bin/sh -c serve", false),
            ("/Applications/Crowbar.app/Contents/MacOS/crowbar", false),
            ("", false),
        ];
        for (command, reaps) in cases {
            assert_eq!(is_a_reaper(command), reaps, "{command}");
        }
    }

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
