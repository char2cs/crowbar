use std::collections::BTreeMap;
use std::sync::Mutex;

use protocol::PaneId;

use crate::pane_host::slot::inbox::host::frame_kind::FrameKind;
use crate::pane_host::slot::inbox::host::host_report::HostReport;
use crate::pane_host::slot::inbox::inbound::Inbound;
use crate::pane_host::slot::inbox::message::ipc_message::IpcMessage;

pub(crate) const COALESCABLE_BACKLOG: usize = 256;
pub(crate) const MAX_MESSAGE_BYTES: usize = 1 << 20;
const COALESCABLE_KINDS: [&str; 3] = ["pane.setState", "pane.setTitle", "shell.hover"];

pub(crate) struct Gate {
    sink: async_channel::Sender<Inbound>,
    dropped: Mutex<BTreeMap<PaneId, u64>>,
}

impl Gate {
    pub(crate) fn new(sink: async_channel::Sender<Inbound>) -> Self {
        Self {
            sink,
            dropped: Mutex::default(),
        }
    }

    pub(crate) fn sink(&self) -> async_channel::Sender<Inbound> {
        self.sink.clone()
    }

    pub(crate) fn admit(
        &self,
        pane: PaneId,
        text: &str,
    ) {
        if text.len() > MAX_MESSAGE_BYTES {
            return self.push(Inbound::host(pane, HostReport::Oversized(text.len())));
        }
        if self.sink.len() >= COALESCABLE_BACKLOG && is_coalescable(text) {
            return self.drop_frame(pane);
        }
        let text = text.to_owned();
        self.push(IpcMessage { pane, text }.into());
    }

    pub(crate) fn take_dropped(
        &self,
        pane: &PaneId,
    ) -> u64 {
        self.dropped
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
            .remove(pane)
            .unwrap_or(0)
    }

    fn drop_frame(
        &self,
        pane: PaneId,
    ) {
        let first = {
            let mut dropped = self
                .dropped
                .lock()
                .unwrap_or_else(std::sync::PoisonError::into_inner);
            let count = dropped.entry(pane.clone()).or_insert(0);
            *count += 1;
            *count == 1
        };
        if first {
            self.push(Inbound::host(pane, HostReport::Coalesced));
        }
    }

    fn push(
        &self,
        inbound: Inbound,
    ) {
        if self.sink.try_send(inbound).is_err() {
            tracing::warn!("the pane host inbox is closed; a pane message was lost");
        }
    }
}

fn is_coalescable(text: &str) -> bool {
    serde_json::from_str::<FrameKind<'_>>(text)
        .is_ok_and(|frame| COALESCABLE_KINDS.contains(&frame.kind))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn gate() -> (Gate, async_channel::Receiver<Inbound>) {
        let (sink, inbox) = async_channel::unbounded();
        (Gate::new(sink), inbox)
    }

    fn pane() -> PaneId {
        PaneId::new("p1").unwrap()
    }

    fn page(text: &str) -> Inbound {
        let text = text.to_owned();
        IpcMessage { pane: pane(), text }.into()
    }

    fn refused(report: HostReport) -> Inbound {
        Inbound::host(pane(), report)
    }

    const REGISTER: &str =
        r#"{"sdk":1,"kind":"pane.register","typeId":"core.chat","sdkVersion":"1.0"}"#;
    const TITLE: &str = r#"{"sdk":1,"kind":"pane.setTitle","title":"x"}"#;

    #[test]
    fn a_full_backlog_drops_only_latest_wins_frames_and_never_the_register() {
        let (gate, inbox) = gate();
        for _ in 0..COALESCABLE_BACKLOG {
            gate.admit(pane(), TITLE);
        }
        assert_eq!(inbox.len(), COALESCABLE_BACKLOG, "backlog filled");
        gate.admit(pane(), TITLE);
        gate.admit(pane(), TITLE);
        gate.admit(pane(), REGISTER);
        let queued: Vec<Inbound> = std::iter::from_fn(|| inbox.try_recv().ok())
            .skip(COALESCABLE_BACKLOG)
            .collect();
        assert_eq!(
            queued,
            [refused(HostReport::Coalesced), page(REGISTER)],
            "one notice for the burst, then the register"
        );
        assert_eq!(gate.take_dropped(&pane()), 2, "counted");
        assert_eq!(gate.take_dropped(&pane()), 0, "taken once");
    }

    const SHELL_CASES: [&str; 5] = [
        r#"{"sdk":1,"kind":"shell.files-dropped","paths":["/etc/hosts"],"x":1,"y":2}"#,
        r#"{"kind":"shell.files-dropped","kind":"shell.files-dropped","paths":[],"x":1,"y":2}"#,
        r#"{"sdk":1,"kind":"shell.focus"}"#,
        r#"{"sdk":1,"kind":"shell.pointer","x":1,"y":2}"#,
        "\u{1}dropped",
    ];

    #[test]
    fn whatever_a_page_posts_arrives_as_that_page_and_never_as_the_host() {
        let (gate, inbox) = gate();
        for text in SHELL_CASES {
            gate.admit(pane(), text);
        }
        let admitted: Vec<Inbound> = std::iter::from_fn(|| inbox.try_recv().ok()).collect();
        assert_eq!(admitted, SHELL_CASES.map(page));
    }

    #[test]
    fn an_oversized_frame_is_replaced_by_a_notice_with_its_size() {
        let (gate, inbox) = gate();
        gate.admit(pane(), &"x".repeat(MAX_MESSAGE_BYTES + 1));
        assert_eq!(
            inbox.try_recv().ok(),
            Some(refused(HostReport::Oversized(MAX_MESSAGE_BYTES + 1))),
            "notice"
        );
    }
}
