use layout::{Layout, PaneInstance};
use protocol::{
    DisplayText, ErrorCode, PaneFrame, PaneId, PanelContext, Params, RequestId, RpcError,
    RpcOutcome, RpcResponse, ShellFrame,
};
use serde_json::Value;

use crate::error::{Error, Result};
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::page::ipc::extension_event::ExtensionEvent;
use crate::pane_host::panel::sidebar_panel::{FOLDER_ID, THREAD_ID, instance_of};
use crate::pane_host::reconcile::Failures;
use crate::pane_host::slot::HostEvent;

const BYTES_PER_KIBIBYTE: usize = 1024;
const MODAL_FOLDER: &str = "folder";
const MODAL_THREAD: &str = "thread";

fn panel_context(params: Option<&Params>) -> Result<PanelContext> {
    let held = |key| {
        params
            .and_then(|params| params.get(key))
            .map(DisplayText::new)
            .transpose()
    };
    let either = |pane, modal| match held(pane)? {
        Some(id) => Ok(Some(id)),
        None => held(modal),
    };
    Ok(PanelContext {
        thread_id: either(THREAD_ID, MODAL_THREAD)?,
        folder_id: either(FOLDER_ID, MODAL_FOLDER)?,
    })
}

fn too_large(
    id: RequestId,
    limit: usize,
) -> Result<ShellFrame> {
    let kibibytes = limit / BYTES_PER_KIBIBYTE;
    let said = DisplayText::new(format!(
        "This answer is too large to show here (the limit is {kibibytes} KiB)."
    ))?;
    let refused = RpcOutcome::Err(RpcError::new(ErrorCode::Rejected, said));
    Ok(ShellFrame::Response(RpcResponse::new(id, refused)))
}

pub(crate) fn context_change(
    runtime: &PaneRuntime,
    instance: Option<&PaneInstance>,
) -> Result<Option<ShellFrame>> {
    if !runtime.is_mounted() || runtime.type_id.extension().is_none() {
        return Ok(None);
    }
    let before = panel_context(runtime.page_params.as_ref())?;
    let after = panel_context(instance.map(|instance| &instance.params))?;
    Ok((before != after).then_some(ShellFrame::PanelContextChange(after)))
}

impl PaneHost {
    pub(crate) fn on_page_call(
        &mut self,
        pane: &PaneId,
        frame: PaneFrame,
        layout: &Layout,
    ) -> Result<Vec<HostEvent>> {
        let owner = self.panes.get(pane).and_then(|r| r.type_id.extension());
        let Some(extension) = owner else {
            return self.refuse_core_call(pane, frame);
        };
        let PaneFrame::Request { id, method, params } = frame else {
            return self.on_context_or_subscription(pane, frame, layout);
        };
        if self.is_halted(pane) {
            return self.refuse_request(pane, id, &method);
        }
        let context = self.context_in(pane, layout)?;
        Ok(vec![HostEvent::PageRequested {
            pane: pane.clone(),
            id,
            extension,
            method,
            params,
            thread: context.thread_id.map(|thread| thread.to_string()),
            folder: context.folder_id.map(|folder| folder.to_string()),
        }])
    }

    fn on_context_or_subscription(
        &mut self,
        pane: &PaneId,
        frame: PaneFrame,
        layout: &Layout,
    ) -> Result<Vec<HostEvent>> {
        if matches!(frame, PaneFrame::PanelContext) {
            let context = self.context_in(pane, layout)?;
            self.send(pane, &ShellFrame::PanelContext(context))?;
            return Ok(Vec::new());
        }
        self.keep_subscription(pane, frame);
        Ok(Vec::new())
    }

    fn refuse_core_call(
        &mut self,
        pane: &PaneId,
        frame: PaneFrame,
    ) -> Result<Vec<HostEvent>> {
        match frame {
            PaneFrame::Request { id, method, .. } => self.refuse_request(pane, id, &method),
            PaneFrame::Subscribe { event, .. } => {
                self.refuse(pane, format!("no extension serves the event {event}"))
            },
            PaneFrame::Unsubscribe { .. } => Ok(Vec::new()),
            _ => self.refuse(pane, "no extension serves this frame".to_owned()),
        }
    }

    fn keep_subscription(
        &mut self,
        pane: &PaneId,
        frame: PaneFrame,
    ) {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return;
        };
        match frame {
            PaneFrame::Subscribe { id, event } => {
                runtime.subscriptions.insert(id, event);
            },
            PaneFrame::Unsubscribe { id } => {
                runtime.subscriptions.remove(&id);
            },
            _ => {},
        }
    }

    fn is_halted(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.panes.get(pane).is_some_and(|runtime| {
            matches!(
                runtime.phase,
                PanePhase::Failed(_) | PanePhase::Withheld(_) | PanePhase::NeedsApproval(_)
            )
        })
    }

    fn context_in(
        &self,
        pane: &PaneId,
        layout: &Layout,
    ) -> Result<PanelContext> {
        let instance = instance_of(&self.panels, layout, pane);
        panel_context(instance.map(|instance| &instance.params))
    }

    pub fn answer(
        &self,
        pane: &PaneId,
        id: RequestId,
        answer: std::result::Result<Value, RpcError>,
    ) -> Result<Vec<HostEvent>> {
        if self.slot_of(pane).is_err() {
            return Ok(Vec::new());
        }
        let events = match &answer {
            Err(error) if error.code() == ErrorCode::NeedsApproval => {
                vec![HostEvent::ModalNeedsApproval { pane: pane.clone() }]
            },
            _ => Vec::new(),
        };
        let outcome = answer.map_or_else(RpcOutcome::Err, RpcOutcome::Ok);
        let frame = ShellFrame::Response(RpcResponse::new(id, outcome));
        match self.send(pane, &frame) {
            Err(Error::Frame(protocol::Error::FrameTooLarge { limit, .. })) => {
                self.send(pane, &too_large(id, limit)?)?;
            },
            sent => sent?,
        }
        Ok(events)
    }

    pub fn deliver_event(
        &self,
        event: ExtensionEvent,
    ) -> Result<()> {
        let listeners: Vec<&PaneId> = self
            .panes
            .iter()
            .filter(|(_, runtime)| runtime.listens(&event))
            .map(|(pane, _)| pane)
            .collect();
        let frame = ShellFrame::ExtensionEvent {
            extension_id: event.extension_id,
            space_id: event.space_id,
            name: event.name,
            payload: event.payload,
        };
        let mut failures = Failures::default();
        for pane in listeners {
            failures.note(self.send(pane, &frame));
        }
        failures.into_first().map_or(Ok(()), Err)
    }
}

#[cfg(test)]
mod tests {
    use protocol::{EventName, ExtensionId, MethodName, encode};
    use serde_json::json;

    use super::*;
    use crate::pane_host::slot::IpcMessage;
    use crate::test_support::{Fixture, fixture, frames_sent, instance, register};

    const REVIEW: &str = "ext.git.review";
    const CHANGED: &str = "git.review-changed";

    fn of(
        params: &[(&str, &str)],
        pane: &str,
        type_id: &str,
    ) -> PaneInstance {
        let params = params
            .iter()
            .try_fold(Params::default(), |params, (key, value)| {
                params.with(*key, *value)
            })
            .unwrap();
        PaneInstance {
            params,
            ..instance(pane, type_id)
        }
    }

    fn hosted(panes: &[PaneInstance]) -> Fixture {
        let mut f = fixture();
        let ids: Vec<&str> = panes.iter().map(|pane| pane.pane_id.as_str()).collect();
        let focused = ids.first().copied();
        f.sync(panes, &ids, focused);
        for pane in panes {
            register(&mut f, pane.pane_id.as_str(), pane.type_id.as_str());
        }
        f
    }

    fn review(params: &[(&str, &str)]) -> Fixture {
        hosted(&[of(params, "r", REVIEW)])
    }

    fn pane(id: &str) -> PaneId {
        PaneId::new(id).unwrap()
    }

    fn post(
        f: &mut Fixture,
        id: &str,
        frame: &PaneFrame,
    ) -> Vec<HostEvent> {
        let text = encode(frame).unwrap();
        f.ipc(IpcMessage {
            pane: pane(id),
            text,
        })
    }

    fn request(id: u64) -> PaneFrame {
        PaneFrame::Request {
            id: RequestId::new(id),
            method: MethodName::new("git.status").unwrap(),
            params: json!({"workspace": "w1"}),
        }
    }

    fn requested(
        thread: Option<&str>,
        folder: Option<&str>,
    ) -> HostEvent {
        HostEvent::PageRequested {
            pane: pane("r"),
            id: RequestId::new(3),
            extension: ExtensionId::new("git").unwrap(),
            method: MethodName::new("git.status").unwrap(),
            params: json!({"workspace": "w1"}),
            thread: thread.map(Into::into),
            folder: folder.map(Into::into),
        }
    }

    fn responses(f: &Fixture) -> Vec<(RequestId, RpcOutcome)> {
        frames_sent(&f.mock)
            .into_iter()
            .filter_map(|frame| match frame {
                ShellFrame::Response(response) => Some((response.id(), response.outcome().clone())),
                _ => None,
            })
            .collect()
    }

    #[test]
    fn a_request_from_an_extension_page_is_forwarded_with_its_owner_and_ids() {
        type Case<'a> = (
            &'a str,
            &'a [(&'a str, &'a str)],
            Option<&'a str>,
            Option<&'a str>,
        );
        let cases: &[Case<'_>] = &[
            (
                "a thread's tab",
                &[("threadId", "t1"), ("folderId", "f1")],
                Some("t1"),
                Some("f1"),
            ),
            ("a modal's folder", &[("folder", "f2")], None, Some("f2")),
            ("a modal's thread", &[("thread", "t2")], Some("t2"), None),
            ("no ids", &[], None, None),
        ];
        for (name, params, thread, folder) in cases {
            let mut f = review(params);
            let events = post(&mut f, "r", &request(3));
            assert_eq!(events, [requested(*thread, *folder)], "{name}");
            assert_eq!(responses(&f), [], "{name}: not answered yet");
        }
    }

    #[test]
    fn a_halted_page_is_answered_at_once_and_nothing_is_forwarded() {
        let cases = [
            (protocol::StatusKind::Disabled, ErrorCode::Unavailable),
            (
                protocol::StatusKind::NeedsApproval,
                ErrorCode::NeedsApproval,
            ),
        ];
        for (kind, code) in cases {
            let mut f = review(&[]);
            let git = ExtensionId::new("git").unwrap();
            let status = protocol::ExtensionStatus::new(git, kind, None);
            f.host
                .extension_status(&status, &|_| true, &f.layout)
                .unwrap();
            let events = post(&mut f, "r", &request(3));
            assert!(
                !events
                    .iter()
                    .any(|event| matches!(event, HostEvent::PageRequested { .. })),
                "{kind:?}"
            );
            let answered = matches!(
                responses(&f).as_slice(),
                [(_, RpcOutcome::Err(error))] if error.code() == code
            );
            assert!(answered, "{kind:?}");
        }
    }

    fn error(code: ErrorCode) -> RpcError {
        RpcError::new(code, DisplayText::new("no").unwrap())
    }

    #[test]
    fn an_answer_reaches_the_page_and_a_needed_approval_marks_its_modal() {
        let approval = vec![HostEvent::ModalNeedsApproval { pane: pane("r") }];
        let cases = [
            ("a result", Ok(json!([1])), Vec::new()),
            ("a refusal", Err(error(ErrorCode::Rejected)), Vec::new()),
            (
                "an approval",
                Err(error(ErrorCode::NeedsApproval)),
                approval,
            ),
        ];
        for (name, answer, events) in cases {
            let f = review(&[]);
            let outcome = answer.clone().map_or_else(RpcOutcome::Err, RpcOutcome::Ok);
            let marked = f
                .host
                .answer(&pane("r"), RequestId::new(3), answer)
                .unwrap();
            assert_eq!(marked, events, "{name}");
            assert_eq!(responses(&f), [(RequestId::new(3), outcome)], "{name}");
        }
    }

    #[test]
    fn an_answer_over_the_frame_limit_is_refused_in_plain_words() {
        let f = review(&[]);
        let huge = json!("x".repeat(protocol::MAX_FRAME_BYTES));
        f.host
            .answer(&pane("r"), RequestId::new(3), Ok(huge))
            .unwrap();
        let said = "This answer is too large to show here (the limit is 256 KiB).";
        assert!(matches!(
            responses(&f).as_slice(),
            [(_, RpcOutcome::Err(error))]
                if error.code() == ErrorCode::Rejected && error.message().as_str() == said
        ));
    }

    #[test]
    fn a_page_that_has_not_registered_yet_is_still_answered() {
        let mut f = fixture();
        f.sync(&[instance("r", REVIEW)], &["r"], Some("r"));
        let events = post(&mut f, "r", &request(3));
        assert_eq!(events, [requested(Some("r"), None)]);
        f.host
            .answer(&pane("r"), RequestId::new(3), Ok(json!(1)))
            .unwrap();
        assert_eq!(responses(&f).len(), 1);
    }

    #[test]
    fn an_answer_for_a_pane_without_a_page_is_dropped() {
        let f = review(&[]);
        let events = f
            .host
            .answer(&pane("gone"), RequestId::new(3), Ok(json!(1)))
            .unwrap();
        assert_eq!(events, []);
        assert_eq!(responses(&f), []);
    }

    fn event(extension: &str) -> ExtensionEvent {
        ExtensionEvent {
            extension_id: ExtensionId::new(extension).unwrap(),
            space_id: None,
            name: EventName::new(CHANGED).unwrap(),
            payload: json!({"n": 1}),
        }
    }

    fn deliveries(f: &Fixture) -> usize {
        frames_sent(&f.mock)
            .iter()
            .filter(|frame| matches!(frame, ShellFrame::ExtensionEvent { .. }))
            .count()
    }

    fn subscribe(
        f: &mut Fixture,
        pane: &str,
        id: u64,
    ) {
        let event = EventName::new(CHANGED).unwrap();
        let frame = PaneFrame::Subscribe {
            id: RequestId::new(id),
            event,
        };
        assert_eq!(post(f, pane, &frame), [], "nothing for the shell");
    }

    fn two_reviews_and_a_chat() -> Fixture {
        let panes = [
            of(&[], "a", REVIEW),
            of(&[], "b", REVIEW),
            of(&[], "c", "core.chat"),
        ];
        hosted(&panes)
    }

    #[test]
    fn an_event_reaches_once_each_subscribed_page_of_its_extension() {
        let cases = [("git", 1), ("draw", 0)];
        for (extension, delivered) in cases {
            let mut f = two_reviews_and_a_chat();
            subscribe(&mut f, "a", 1);
            subscribe(&mut f, "a", 2);
            f.host.deliver_event(event(extension)).unwrap();
            assert_eq!(deliveries(&f), delivered, "{extension}");
        }
    }

    #[test]
    fn a_left_or_destroyed_subscription_is_not_delivered_to() {
        let leave = PaneFrame::Unsubscribe {
            id: RequestId::new(1),
        };
        let mut f = two_reviews_and_a_chat();
        subscribe(&mut f, "a", 1);
        post(&mut f, "a", &leave);
        f.host.deliver_event(event("git")).unwrap();
        assert_eq!(deliveries(&f), 0, "unsubscribed");
        subscribe(&mut f, "b", 1);
        f.sync(&[], &[], None);
        f.host.deliver_event(event("git")).unwrap();
        assert_eq!(deliveries(&f), 0, "unmounted");
    }

    fn contexts(f: &Fixture) -> Vec<ShellFrame> {
        frames_sent(&f.mock)
            .into_iter()
            .filter(|frame| {
                matches!(
                    frame,
                    ShellFrame::PanelContext(_) | ShellFrame::PanelContextChange(_)
                )
            })
            .collect()
    }

    fn context(
        thread: &str,
        folder: Option<&str>,
    ) -> PanelContext {
        PanelContext {
            thread_id: Some(DisplayText::new(thread).unwrap()),
            folder_id: folder.map(|id| DisplayText::new(id).unwrap()),
        }
    }

    #[test]
    fn a_page_asks_for_its_context_and_hears_when_it_changes() {
        let mut f = review(&[("threadId", "t1")]);
        post(&mut f, "r", &PaneFrame::PanelContext);
        assert_eq!(
            contexts(&f),
            [ShellFrame::PanelContext(context("t1", None))]
        );
        let moved = [of(&[("threadId", "t2"), ("folderId", "f")], "r", REVIEW)];
        f.sync(&moved, &["r"], Some("r"));
        assert_eq!(
            contexts(&f).last(),
            Some(&ShellFrame::PanelContextChange(context("t2", Some("f"))))
        );
        f.sync(&moved, &["r"], Some("r"));
        assert_eq!(contexts(&f).len(), 2, "unchanged sends nothing");
    }

    #[test]
    fn a_core_page_gets_no_context_and_no_change() {
        let mut f = hosted(&[of(&[("threadId", "t1")], "c", "core.chat")]);
        post(&mut f, "c", &PaneFrame::PanelContext);
        f.sync(
            &[of(&[("threadId", "t2")], "c", "core.chat")],
            &["c"],
            Some("c"),
        );
        assert_eq!(contexts(&f), []);
    }
}
