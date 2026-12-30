use protocol::{
    DisplayText, ErrorCode, ExternalUrl, PaneFrame, PaneId, RequestId, RpcError, RpcOutcome,
    RpcResponse, ShellFrame,
};
use serde_json::Value;

use super::modal_frames::modal_events;
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::slot::HostEvent;

const UNSERVED: &str = "this shell does not serve that yet";

impl PaneHost {
    pub(crate) fn on_page_ask(
        &mut self,
        pane: PaneId,
        frame: PaneFrame,
    ) -> Result<Vec<HostEvent>> {
        match frame {
            PaneFrame::OpenExternal { id, url } => self.open_link(&pane, (id, url)),
            PaneFrame::OpenFile { id, .. }
            | PaneFrame::OpenRow { id, .. }
            | PaneFrame::OpenThread { id, .. }
            | PaneFrame::NewThread { id, .. }
            | PaneFrame::OpenSettings { id } => self.refuse_unserved(&pane, id),
            frame => Ok(modal_events(pane, frame)),
        }
    }

    fn open_link(
        &mut self,
        pane: &PaneId,
        (id, url): (Option<RequestId>, ExternalUrl),
    ) -> Result<Vec<HostEvent>> {
        if let Some(id) = id {
            self.respond(pane, (id, RpcOutcome::Ok(Value::Null)))?;
        }
        Ok(vec![HostEvent::OpenExternal { url }])
    }

    fn refuse_unserved(
        &mut self,
        pane: &PaneId,
        id: RequestId,
    ) -> Result<Vec<HostEvent>> {
        let error = RpcError::new(ErrorCode::Unavailable, DisplayText::new(UNSERVED)?);
        self.respond(pane, (id, RpcOutcome::Err(error)))?;
        Ok(Vec::new())
    }

    fn respond(
        &mut self,
        pane: &PaneId,
        (id, outcome): (RequestId, RpcOutcome),
    ) -> Result<()> {
        self.send(pane, &ShellFrame::Response(RpcResponse::new(id, outcome)))
    }
}

#[cfg(test)]
mod tests {
    use protocol::{FolderId, SpacePath, ThreadId, encode};

    use super::*;
    use crate::pane_host::slot::IpcMessage;
    use crate::test_support::{Fixture, fixture, frames_sent, instance, register};

    fn started() -> Fixture {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        f
    }

    fn post(
        f: &mut Fixture,
        frame: &PaneFrame,
    ) -> Vec<HostEvent> {
        let text = encode(frame).unwrap();
        f.ipc(IpcMessage {
            pane: PaneId::new("p1").unwrap(),
            text,
        })
    }

    fn answers(f: &Fixture) -> Vec<(u64, Option<Value>)> {
        frames_sent(&f.mock)
            .into_iter()
            .filter_map(|frame| match frame {
                ShellFrame::Response(response) => Some(response),
                _ => None,
            })
            .map(|response| match response.outcome() {
                RpcOutcome::Ok(value) => (response.id().get(), Some(value.clone())),
                RpcOutcome::Err(_) => (response.id().get(), None),
            })
            .collect()
    }

    fn unserved() -> [PaneFrame; 5] {
        let id = RequestId::new;
        [
            PaneFrame::OpenFile {
                id: id(1),
                path: SpacePath::new("src/a.ts").unwrap(),
            },
            PaneFrame::OpenRow {
                id: id(2),
                folder_id: FolderId::new("f1").unwrap(),
            },
            PaneFrame::OpenThread {
                id: id(3),
                thread_id: ThreadId::new("t1").unwrap(),
            },
            PaneFrame::NewThread {
                id: id(4),
                folder_id: None,
                flow: None,
                text: None,
            },
            PaneFrame::OpenSettings { id: id(5) },
        ]
    }

    #[test]
    fn an_ask_the_desktop_does_not_serve_yet_is_answered_with_an_error_and_fails_no_page() {
        let mut f = started();
        for frame in unserved().iter().cycle().take(20) {
            assert_eq!(post(&mut f, frame), [], "{frame:?}");
        }
        let expected: Vec<_> = (0..20).map(|nth| (nth % 5 + 1, None)).collect();
        assert_eq!(answers(&f), expected);
    }

    fn asked_to_open(id: Option<u64>) -> Vec<(u64, Option<Value>)> {
        let url = ExternalUrl::new("https://example.com/").unwrap();
        let mut f = started();
        let frame = PaneFrame::OpenExternal {
            id: id.map(RequestId::new),
            url: url.clone(),
        };
        assert_eq!(post(&mut f, &frame), [HostEvent::OpenExternal { url }]);
        answers(&f)
    }

    #[test]
    fn an_external_link_opens_and_is_answered_only_when_it_asks_for_an_answer() {
        let cases = [(None, vec![]), (Some(7), vec![(7, Some(Value::Null))])];
        for (id, answered) in cases {
            assert_eq!(asked_to_open(id), answered, "{id:?}");
        }
    }
}
