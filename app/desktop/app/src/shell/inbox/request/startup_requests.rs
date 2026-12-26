use gpui::App;
use startup::Actions;

use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::{Requests, send};

#[derive(Debug, Clone)]
pub(crate) struct StartupRequests(pub(crate) Requests);

impl Actions for StartupRequests {
    fn perform(
        &self,
        command: startup::Command,
        _cx: &mut App,
    ) {
        send(&self.0, ShellRequest::Startup(command));
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn a_startup_command_becomes_a_shell_request(cx: &mut TestAppContext) {
        let (requests, queue) = async_channel::unbounded();
        let actions = StartupRequests(requests);
        cx.update(|cx| actions.perform(startup::Command::OpenLog, cx));
        assert_eq!(
            queue.try_recv(),
            Ok(ShellRequest::Startup(startup::Command::OpenLog)),
            "queued for the shell"
        );
    }
}
