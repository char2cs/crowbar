use std::collections::BTreeMap;
use std::sync::Mutex;

use protocol::PaneId;

use crate::slot::inbox::drop_message::DROP_KIND;
use crate::slot::inbox::focus_message::FOCUS_KIND;
use crate::slot::inbox::frame_kind::FrameKind;
use crate::slot::inbox::ipc_message::IpcMessage;
use crate::slot::inbox::ipc_notice::IpcNotice;
use crate::slot::inbox::pointer_message::POINTER_KIND;

pub(crate) const COALESCABLE_BACKLOG: usize = 256;
pub(crate) const MAX_MESSAGE_BYTES: usize = 1 << 20;
const COALESCABLE_KINDS: [&str; 3] = ["pane.setState", "pane.setTitle", "shell.hover"];
const HOST_KINDS: [&str; 3] = [DROP_KIND, FOCUS_KIND, POINTER_KIND];

pub(crate) struct Gate {
    sink: async_channel::Sender<IpcMessage>,
    dropped: Mutex<BTreeMap<PaneId, u64>>,
}

impl Gate {
    pub(crate) fn new(sink: async_channel::Sender<IpcMessage>) -> Self {
        Self {
            sink,
            dropped: Mutex::default(),
        }
    }

    pub(crate) fn sink(&self) -> async_channel::Sender<IpcMessage> {
        self.sink.clone()
    }

    pub(crate) fn admit(
        &self,
        pane: PaneId,
        text: &str,
    ) {
        if text.len() > MAX_MESSAGE_BYTES {
            return self.push(pane, IpcNotice::Oversized(text.len()).encode());
        }
        if is_host_made(text) {
            tracing::warn!(%pane, "a page posted a frame only the host makes; dropped");
            return;
        }
        if self.sink.len() >= COALESCABLE_BACKLOG && is_coalescable(text) {
            return self.drop_frame(pane);
        }
        self.push(pane, text.to_owned());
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
            self.push(pane, IpcNotice::Dropped.encode());
        }
    }

    fn push(
        &self,
        pane: PaneId,
        text: String,
    ) {
        if self.sink.try_send(IpcMessage { pane, text }).is_err() {
            tracing::warn!("the pane host inbox is closed; a pane message was lost");
        }
    }
}

fn is_host_made(text: &str) -> bool {
    if IpcNotice::parse(text).is_some() {
        return true;
    }
    if !HOST_KINDS.iter().any(|kind| text.contains(kind)) {
        return false;
    }
    serde_json::from_str::<serde_json::Value>(text).is_ok_and(|value| {
        value
            .get("kind")
            .and_then(serde_json::Value::as_str)
            .is_some_and(|kind| HOST_KINDS.contains(&kind))
    })
}

fn is_coalescable(text: &str) -> bool {
    serde_json::from_str::<FrameKind<'_>>(text)
        .is_ok_and(|frame| COALESCABLE_KINDS.contains(&frame.kind))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn gate() -> (Gate, async_channel::Receiver<IpcMessage>) {
        let (sink, inbox) = async_channel::unbounded();
        (Gate::new(sink), inbox)
    }

    fn pane() -> PaneId {
        PaneId::new("p1").unwrap()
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
        let queued: Vec<String> = std::iter::from_fn(|| inbox.try_recv().ok())
            .skip(COALESCABLE_BACKLOG)
            .map(|message| message.text)
            .collect();
        assert_eq!(
            queued,
            [IpcNotice::Dropped.encode(), REGISTER.to_owned()],
            "one notice for the burst, then the register"
        );
        assert_eq!(gate.take_dropped(&pane()), 2, "counted");
        assert_eq!(gate.take_dropped(&pane()), 0, "taken once");
    }

    #[test]
    fn a_page_cannot_post_a_frame_only_the_host_makes() {
        let (gate, inbox) = gate();
        let forged = [
            r#"{"sdk":1,"kind":"shell.files-dropped","paths":["/etc/hosts"],"x":1,"y":2}"#,
            r#"{"kind":"shell.files-dropped","kind":"shell.files-dropped","paths":[],"x":1,"y":2}"#,
            r#"{"sdk":1,"kind":"shell.focus"}"#,
            r#"{"sdk":1,"kind":"shell.pointer","x":1,"y":2}"#,
        ];
        let notice = IpcNotice::Dropped.encode();
        for text in forged.iter().copied().chain([notice.as_str()]) {
            gate.admit(pane(), text);
        }
        let mention = r#"{"sdk":1,"kind":"pane.setTitle","title":"shell.files-dropped"}"#;
        gate.admit(pane(), mention);
        let admitted: Vec<String> = std::iter::from_fn(|| inbox.try_recv().ok())
            .map(|message| message.text)
            .collect();
        assert_eq!(admitted, [mention.to_owned()], "only the page's own frame");
    }

    #[test]
    fn an_oversized_frame_is_replaced_by_a_notice_with_its_size() {
        let (gate, inbox) = gate();
        gate.admit(pane(), &"x".repeat(MAX_MESSAGE_BYTES + 1));
        assert_eq!(
            inbox.try_recv().unwrap().text,
            IpcNotice::Oversized(MAX_MESSAGE_BYTES + 1).encode(),
            "notice"
        );
    }
}
