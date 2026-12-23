use std::sync::Arc;

use protocol::{RequestId, RpcError};
use serde_json::Value;

use crate::extensions::invocation::actions::action_call::ActionCall;
use crate::extensions::invocation::actions::page_answer;
use crate::extensions::invocation::actions::request::action_origin::ActionOrigin;
use crate::extensions::invocation::actions::request::action_target::ActionTarget;
use crate::model::live::{Hub, Outcome, State};
use crate::model::sidebar::reads::host_of;
use crate::store::Store;

#[derive(Debug, Clone, PartialEq)]
pub struct PageCall {
    pub extension: String,
    pub action: String,
    pub values: Option<Value>,
    pub thread: Option<String>,
    pub folder: Option<String>,
    pub pane: String,
    pub request: RequestId,
}

impl Store {
    pub fn run_page_action(
        &self,
        tab_space: &str,
        asked: PageCall,
    ) {
        let hub = Arc::clone(&self.hub);
        let outcome = Arc::clone(&self.commands.outcome);
        let tab_space = tab_space.to_owned();
        self.commands
            .handle
            .spawn(async move { outcome(answered(&hub, &tab_space, asked).await) });
    }
}

async fn answered(
    hub: &Hub,
    tab_space: &str,
    asked: PageCall,
) -> Outcome {
    let target = hub.read(|state| posted(state, tab_space, &asked));
    Outcome::PageAnswered {
        result: sent(target).await,
        pane: asked.pane,
        request: asked.request,
    }
}

async fn sent(target: Option<(daemonapi::Client, ActionCall)>) -> Result<Value, RpcError> {
    let Some((client, call)) = target else {
        return Err(page_answer::no_host());
    };
    page_answer::of(client.send(call.call()).await)
}

fn posted(
    state: &State,
    tab_space: &str,
    asked: &PageCall,
) -> Option<(daemonapi::Client, ActionCall)> {
    let space = space_of(state, asked).unwrap_or_else(|| tab_space.to_owned());
    let slot = host_of(state, &space)?;
    let call = ActionCall {
        extension: asked.extension.clone(),
        action: asked.action.clone(),
        origin: ActionOrigin::Page,
        values: asked.values.clone(),
        target: ActionTarget {
            space: Some(space),
            folder: asked.folder.clone(),
            thread: asked.thread.clone(),
        },
        operation: None,
        consent: None,
        resume_consent: None,
    };
    Some((slot.client.clone(), call))
}

fn space_of(
    state: &State,
    asked: &PageCall,
) -> Option<String> {
    let mut stores = state.hosts.iter().map(|slot| &slot.store);
    stores.find_map(|store| {
        let thread = asked.thread.as_deref();
        let by_thread = thread.and_then(|id| Some(store.threads.get(id)?.space_id.clone()));
        let folder = asked.folder.as_deref();
        by_thread.or_else(|| folder.and_then(|id| Some(store.folders.get(id)?.space_id.clone())))
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;
    use protocol::ErrorCode;

    const PATH: &str = "/v1/ext/git/action";

    fn asked(
        thread: Option<&str>,
        folder: Option<&str>,
    ) -> PageCall {
        PageCall {
            extension: "git".into(),
            action: "git.diff".into(),
            values: None,
            thread: thread.map(Into::into),
            folder: folder.map(Into::into),
            pane: "pane-1".into(),
            request: RequestId::new(7),
        }
    }

    type Case = (
        Option<&'static str>,
        Option<&'static str>,
        &'static str,
        &'static str,
    );

    const CASES: [Case; 4] = [
        (
            Some("hc"),
            None,
            "gone",
            r#"{"id":"git.diff","origin":"page","spaceId":"p","threadId":"hc"}"#,
        ),
        (
            None,
            Some("r"),
            "gone",
            r#"{"id":"git.diff","origin":"page","spaceId":"p","folderId":"r"}"#,
        ),
        (
            Some("new-chat"),
            None,
            "p",
            r#"{"id":"git.diff","origin":"page","spaceId":"p","threadId":"new-chat"}"#,
        ),
        (
            None,
            None,
            "p",
            r#"{"id":"git.diff","origin":"page","spaceId":"p"}"#,
        ),
    ];

    fn hub_of(state: State) -> Arc<Hub> {
        Hub::new(state, Arc::new(|| {}))
    }

    async fn posted_by(
        asked: PageCall,
        tab_space: &str,
    ) -> (Outcome, Option<Value>) {
        let (state, daemon) = state();
        daemon.ok("POST", PATH, r#"{"value":"{\"n\":1}"}"#);
        let heard = answered(&hub_of(state), tab_space, asked).await;
        let posted = daemon.seen().pop().expect("posted");
        assert_eq!(posted.path, PATH);
        (heard, posted.body)
    }

    #[tokio::test]
    async fn a_page_call_posts_as_the_page_in_the_space_of_its_thread_folder_or_tab() {
        let expected = Outcome::PageAnswered {
            pane: "pane-1".into(),
            request: RequestId::new(7),
            result: Ok(serde_json::from_str(r#"{"n":1}"#).unwrap()),
        };
        let posting =
            CASES.map(|(thread, folder, tab_space, _)| posted_by(asked(thread, folder), tab_space));
        let posted = futures_util::future::join_all(posting).await;
        let bodies = CASES.map(|(.., body)| serde_json::from_str::<Value>(body).ok());
        let (heard, sent): (Vec<_>, Vec<_>) = posted.into_iter().unzip();
        assert_eq!(sent, bodies);
        assert_eq!(heard, CASES.map(|_| expected.clone()));
    }

    #[tokio::test]
    async fn a_call_for_a_space_no_host_holds_is_answered_unavailable_and_posts_nothing() {
        let (state, daemon) = state();
        let hub = hub_of(state);
        let before = daemon.seen().len();
        let heard = answered(&hub, "gone", asked(None, None)).await;
        let code = match heard {
            Outcome::PageAnswered {
                result: Err(error), ..
            } => Some(error.code()),
            _ => None,
        };
        assert_eq!(code, Some(ErrorCode::Unavailable));
        assert_eq!(daemon.seen().len(), before);
    }
}
