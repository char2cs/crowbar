use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::Requests;
use crate::shell::shell_state::seat::Seat;

#[derive(Debug, Clone)]
pub(crate) struct SidebarRequests {
    pub(crate) requests: Requests,
    pub(crate) data: store::SidebarCommands,
    pub(crate) seat: Seat,
}

impl sidebar::Sink for SidebarRequests {
    fn dispatch(
        &self,
        command: sidebar::Command,
    ) -> Result<(), sidebar::Error> {
        let composes = matches!(
            command,
            sidebar::Command::NewThread(_) | sidebar::Command::RunRowAction { .. }
        );
        if store::Store::serves(&command) && !composes {
            return self.data.dispatch(command);
        }
        self.requests
            .try_send(ShellRequest::Sidebar(self.seat, command))
            .map_err(|error| sidebar::Error::Refused {
                reason: format!("the shell is closing: {error}"),
            })
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use protocol::{DaemonRequest, DaemonTransport, RelayEndpoint, RelayScope, Responder};
    use sidebar::{Command, OwnerValues, ProjectId, Sink as _};

    use super::*;

    struct NoDaemon;

    impl DaemonTransport for NoDaemon {
        fn request(
            &self,
            _request: DaemonRequest,
            respond: Responder,
        ) {
            respond(Err(protocol::Error::Timeout));
        }

        fn relay_endpoint(
            &self,
            _scope: &RelayScope,
        ) -> protocol::Result<RelayEndpoint> {
            Err(protocol::Error::Timeout)
        }
    }

    const NOTES: &str = "/nonexistent-crowbar-home/notes.json";

    fn desk() -> store::HostDesk {
        let registry = Arc::new(transport::HostRegistry::in_memory());
        let tokens = Arc::new(transport::MemoryTokenStore::default());
        store::HostDesk {
            book: Arc::new(
                crate::daemon::daemon_link::state::transport_book::TransportBook::new(
                    registry, tokens,
                ),
            ),
            notes: Arc::new(store::HostNotes::open(NOTES.into()).unwrap()),
            extensions: Arc::new(store::extensions::HostExtensionSet::new(Arc::new(NoDaemon))),
        }
    }

    fn data(runtime: &tokio::runtime::Runtime) -> store::Store {
        let transport: Arc<dyn DaemonTransport> = Arc::new(NoDaemon);
        let wiring = store::Ports {
            desk: desk(),
            signal: Arc::new(|| {}),
            outcome: Arc::new(|_| {}),
        };
        store::Store::start(runtime.handle(), &transport, Vec::new(), wiring)
    }

    #[test]
    fn shell_commands_reach_the_queue_and_data_commands_go_to_the_data_layer() {
        let runtime = tokio::runtime::Builder::new_current_thread()
            .build()
            .unwrap();
        let data = data(&runtime);
        let (sender, receiver) = async_channel::unbounded();
        let sink = SidebarRequests {
            requests: sender,
            data: data.commands(store::Follower::MAIN),
            seat: Seat::Main,
        };
        sink.dispatch(Command::OpenSettings).unwrap();
        assert_eq!(
            receiver.try_recv().unwrap(),
            ShellRequest::Sidebar(Seat::Main, Command::OpenSettings),
            "the shell's own command"
        );
        let new = Command::NewThread(ProjectId::from("p"));
        sink.dispatch(new.clone()).unwrap();
        assert_eq!(
            receiver.try_recv().unwrap(),
            ShellRequest::Sidebar(Seat::Main, new),
            "the shell composes a new thread itself"
        );
        let refused = sink.dispatch(Command::NewChat(ProjectId::from("p")));
        assert!(refused.is_err(), "no space is loaded to start a chat in");
        assert!(receiver.try_recv().is_err(), "a data command is not queued");
        drop(receiver);
        let asking = Command::OwnerAction {
            space: ProjectId::from("p"),
            folder: None,
            extension: "git".into(),
            action: "git.add-repo".into(),
            values: Box::new(OwnerValues::Directory {
                title: "Add repository".into(),
                submit: "Add repository".into(),
            }),
        };
        assert!(sink.dispatch(asking).is_err(), "a closed shell refuses");
    }
}
