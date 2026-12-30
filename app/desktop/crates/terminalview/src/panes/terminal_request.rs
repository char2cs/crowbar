use protocol::PaneId;

#[derive(Debug, Clone, PartialEq)]
pub enum TerminalRequest {
    Event {
        pane: PaneId,
        event: crate::Event,
    },
    Session {
        pane: PaneId,
        report: ptysession::Report,
    },
}
