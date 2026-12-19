use crate::daemon::daemon_link::DaemonLink;
use crate::daemon::startup::startup_action::StartupAction;
use crate::shell::inbox::signal::logged::emit;

mod log_open_event;
use log_open_event::LogOpenEvent;

#[cfg(target_os = "macos")]
const OPENER: &str = "open";
#[cfg(not(target_os = "macos"))]
const OPENER: &str = "xdg-open";

pub(crate) fn action_for(command: startup::Command) -> StartupAction {
    match command {
        startup::Command::OpenLog => StartupAction::ShowLog,
        startup::Command::Quit => StartupAction::QuitApp,
        _ => StartupAction::Nothing,
    }
}

pub(crate) fn open_log(link: &DaemonLink) {
    let Some(log) = link.log() else {
        return emit(&LogOpenEvent::NoLog);
    };
    if let Err(error) = std::process::Command::new(OPENER).arg(&log).spawn() {
        emit(&LogOpenEvent::Unopened { error: &error });
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::system::test_support::link_without_daemon;

    #[test]
    fn each_command_maps_to_its_action() {
        const CASES: [(startup::Command, StartupAction); 2] = [
            (startup::Command::OpenLog, StartupAction::ShowLog),
            (startup::Command::Quit, StartupAction::QuitApp),
        ];
        for (command, action) in CASES {
            assert_eq!(action_for(command), action);
        }
    }

    #[test]
    fn opening_a_log_that_does_not_exist_is_harmless() {
        let link = link_without_daemon();
        open_log(&link);
        assert!(link.log().is_none(), "there was never a log to open");
    }
}
