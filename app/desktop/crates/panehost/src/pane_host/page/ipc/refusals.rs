use protocol::{
    DisplayText, ErrorCode, MethodName, PaneId, RequestId, RpcError, RpcOutcome, RpcResponse,
    ShellFrame,
};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::slot::HostEvent;
use crate::pane_host::slot::MAX_MESSAGE_BYTES;

const MAX_CONSECUTIVE_VIOLATIONS: u32 = 8;
const MAX_REASON_CHARS: usize = 256;

fn reason(text: &str) -> Result<DisplayText> {
    Ok(DisplayText::new(
        text.chars().take(MAX_REASON_CHARS).collect::<String>(),
    )?)
}

impl PaneHost {
    pub(crate) fn refuse(
        &mut self,
        pane: &PaneId,
        message: String,
    ) -> Result<Vec<HostEvent>> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(Vec::new());
        };
        tracing::warn!(%pane, page = %runtime.type_id, reason = %message, "a page frame was refused");
        runtime.violations += 1;
        if runtime.violations >= MAX_CONSECUTIVE_VIOLATIONS {
            self.fail(pane, message)?;
            return Ok(Vec::new());
        }
        let frame = ShellFrame::ProtocolError {
            message: reason(&message)?,
        };
        self.send(pane, &frame)?;
        Ok(Vec::new())
    }

    pub(crate) fn refuse_request(
        &mut self,
        pane: &PaneId,
        id: RequestId,
        method: &MethodName,
    ) -> Result<Vec<HostEvent>> {
        let (error, events) = match self.panes.get(pane).map(|runtime| &runtime.phase) {
            Some(PanePhase::NeedsApproval(message)) => (
                RpcError::new(ErrorCode::NeedsApproval, reason(message)?),
                vec![HostEvent::ModalNeedsApproval { pane: pane.clone() }],
            ),
            _ => (
                RpcError::new(
                    ErrorCode::Unavailable,
                    reason(&format!("no extension backend serves {method}"))?,
                ),
                Vec::new(),
            ),
        };
        let frame = ShellFrame::Response(RpcResponse::new(id, RpcOutcome::Err(error)));
        self.send(pane, &frame)?;
        Ok(events)
    }

    pub(crate) fn report_oversized(
        &mut self,
        pane: &PaneId,
        bytes: usize,
    ) -> Result<Vec<HostEvent>> {
        let message =
            format!("a frame of {bytes} bytes was refused; the limit is {MAX_MESSAGE_BYTES}");
        self.refuse(pane, message)
    }

    pub(crate) fn report_coalesced(
        &mut self,
        pane: &PaneId,
    ) -> Result<Vec<HostEvent>> {
        let count = self.gate.take_dropped(pane);
        let message =
            format!("{count} state, title or hover frames were dropped while the shell was busy");
        self.refuse(pane, message)
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneFrame, RequestId, encode};

    use super::*;
    use crate::pane_host::reconcile::PaneDisplay;
    use crate::pane_host::slot::inbox::gate::COALESCABLE_BACKLOG;
    use crate::test_support::{Fixture, fixture, frames_sent, instance, register, warnings_of};

    const REFUSED: [(&str, &str, &str); 3] = [
        ("an unreadable frame", "junk", "invalid message"),
        (
            "a pane type that is no type",
            r#"{"sdk":1,"kind":"pane.open","typeId":"review","params":{}}"#,
            "pane type id",
        ),
        (
            "a frame nothing serves",
            r#"{"sdk":1,"kind":"subscribe","id":5,"event":"git.changed"}"#,
            "no extension serves",
        ),
    ];

    fn started() -> Fixture {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        f
    }

    fn post(
        f: &mut Fixture,
        text: &str,
    ) -> Vec<HostEvent> {
        f.host.gate.admit(PaneId::new("p1").unwrap(), text);
        f.delivered()
    }

    fn errors(f: &Fixture) -> Vec<String> {
        frames_sent(&f.mock)
            .into_iter()
            .filter_map(|frame| match frame {
                ShellFrame::ProtocolError { message } => Some(message.to_string()),
                _ => None,
            })
            .collect()
    }

    fn json(frame: &str) -> String {
        let value: PaneFrame = serde_json::from_str(frame).unwrap();
        encode(&value).unwrap()
    }

    #[test]
    fn a_bad_frame_is_answered_and_the_pane_keeps_working() {
        let cases = [
            ("not json", "not json".to_owned()),
            (
                "an unknown kind",
                r#"{"sdk":1,"kind":"made.up"}"#.to_owned(),
            ),
            (
                "state over the limit",
                format!(
                    r#"{{"sdk":1,"kind":"pane.setState","state":{{"k":"{}"}}}}"#,
                    "x".repeat(70_000)
                ),
            ),
            ("an oversized frame", "x".repeat(MAX_MESSAGE_BYTES + 1)),
        ];
        for (name, text) in cases {
            let mut f = started();
            assert!(post(&mut f, &text).is_empty(), "{name}: no events");
            assert_eq!(errors(&f).len(), 1, "{name}: the pane is told");
            assert_eq!(
                f.host.display(&PaneId::new("p1").unwrap()),
                PaneDisplay::Web,
                "{name}: the pane stays"
            );
            let title = json(r#"{"sdk":1,"kind":"pane.setTitle","title":"ok"}"#);
            assert_eq!(post(&mut f, &title).len(), 1, "{name}: still served");
        }
    }

    fn warned_about(text: &str) -> Vec<String> {
        let mut f = started();
        warnings_of(|| {
            post(&mut f, text);
        })
    }

    #[test]
    fn a_refused_frame_leaves_one_warn_line_naming_the_page_and_the_reason() {
        for (name, text, reason) in REFUSED {
            let lines = warned_about(text);
            let line = lines.join("\n");
            let named = ["p1", "core.chat", reason]
                .iter()
                .all(|wanted| line.contains(wanted));
            assert!(lines.len() == 1 && named, "{name}: {lines:?}");
        }
    }

    #[test]
    fn a_run_of_bad_frames_fails_the_pane_but_a_good_frame_resets_the_run() {
        let mut f = started();
        let good = json(r#"{"sdk":1,"kind":"pane.setTitle","title":"ok"}"#);
        for _ in 0..MAX_CONSECUTIVE_VIOLATIONS - 1 {
            post(&mut f, "junk");
        }
        post(&mut f, &good);
        for _ in 0..MAX_CONSECUTIVE_VIOLATIONS - 1 {
            post(&mut f, "junk");
        }
        assert_eq!(
            f.host.display(&PaneId::new("p1").unwrap()),
            PaneDisplay::Web,
            "reset by the good frame"
        );
        post(&mut f, "junk");
        assert!(
            matches!(
                f.host.display(&PaneId::new("p1").unwrap()),
                PaneDisplay::Error { .. }
            ),
            "failed after a run"
        );
    }

    #[test]
    fn a_request_is_answered_with_an_error_and_a_subscription_is_refused() {
        let mut f = started();
        post(
            &mut f,
            &json(r#"{"sdk":1,"kind":"request","id":4,"method":"git.status","params":null}"#),
        );
        let answered = frames_sent(&f.mock).into_iter().any(|frame| {
            matches!(
                frame,
                ShellFrame::Response(response)
                    if response.id() == RequestId::new(4)
                        && matches!(response.outcome(), RpcOutcome::Err(e) if e.code() == ErrorCode::Unavailable)
            )
        });
        assert!(answered, "the promise rejects");
        post(
            &mut f,
            &json(r#"{"sdk":1,"kind":"subscribe","id":5,"event":"git.changed"}"#),
        );
        assert_eq!(errors(&f).len(), 1, "the subscription is refused out loud");
        assert!(
            post(&mut f, &json(r#"{"sdk":1,"kind":"unsubscribe","id":5}"#)).is_empty(),
            "leaving is always fine"
        );
    }

    #[test]
    fn a_request_from_a_page_needing_approval_is_denied_with_the_reason() {
        let mut f = fixture();
        f.sync(&[instance("p1", "ext.git.review")], &["p1"], Some("p1"));
        register(&mut f, "p1", "ext.git.review");
        let status = protocol::ExtensionStatus::new(
            protocol::ExtensionId::new("git").unwrap(),
            protocol::StatusKind::NeedsApproval,
            Some(DisplayText::new("Git needs approval in Settings").unwrap()),
        );
        f.host
            .extension_status(&status, &|_| true, &f.layout)
            .unwrap();
        let events = post(
            &mut f,
            &json(r#"{"sdk":1,"kind":"request","id":7,"method":"git.status","params":null}"#),
        );
        assert!(
            events.iter().any(|event| matches!(event, HostEvent::ModalNeedsApproval { pane } if pane.as_str() == "p1")),
            "the shell is told so the modal can offer Settings"
        );
        let denied = frames_sent(&f.mock).into_iter().any(|frame| {
            matches!(
                frame,
                ShellFrame::Response(response)
                    if response.id() == RequestId::new(7)
                        && matches!(response.outcome(), RpcOutcome::Err(e)
                            if e.code() == ErrorCode::NeedsApproval
                                && e.message().to_string() == "Git needs approval in Settings")
            )
        });
        assert!(denied, "the promise rejects with the typed error");
    }

    #[test]
    fn dropped_frames_are_counted_and_reported_to_the_pane() {
        let mut f = started();
        let title = json(r#"{"sdk":1,"kind":"pane.setTitle","title":"ok"}"#);
        let pane = PaneId::new("p1").unwrap();
        for _ in 0..COALESCABLE_BACKLOG + 3 {
            f.host.gate.admit(pane.clone(), &title);
        }
        f.delivered();
        let told = errors(&f);
        assert!(told.iter().any(|m| m.starts_with("3 state")), "{told:?}");
    }
}
