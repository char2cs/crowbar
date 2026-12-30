use layout::PaneInstance;
use ptysession::SessionPaths;

use crate::panes::surface::kinds::core::core_panes::TERMINAL;
use crate::panes::surface::terminals::session::chat_hosts::ChatHosts;
use crate::panes::surface::terminals::session::terminal_ids::SESSION_KEY;
use crate::panes::surface::terminals::session::terminal_owner::TerminalOwner;

const PROJECT_ID: &str = "projectId";

#[derive(Debug, Clone, PartialEq, Eq)]
pub(super) enum PrunedSession {
    Chat {
        owner: TerminalOwner,
        session: String,
    },
    ProjectHome {
        project: String,
        session: String,
    },
}

impl PrunedSession {
    pub(super) fn of(pane: &PaneInstance) -> Option<Self> {
        if pane.type_id.as_str() != TERMINAL {
            return None;
        }
        let state = pane.state.as_value();
        let session = state.get(SESSION_KEY)?.as_str()?.to_owned();
        if let Some(owner) = TerminalOwner::of(&pane.params) {
            return Some(Self::Chat { owner, session });
        }
        let project = pane.params.get(PROJECT_ID)?.to_owned();
        Some(Self::ProjectHome { project, session })
    }

    pub(super) fn host(
        &self,
        hosts: &ChatHosts,
    ) -> Option<String> {
        match self {
            Self::Chat { owner, .. } => hosts.host(owner),
            Self::ProjectHome { project, .. } => hosts.project_host(project),
        }
    }

    pub(super) fn paths(&self) -> ptysession::Result<SessionPaths> {
        match self {
            Self::Chat { owner, .. } => owner.base(),
            Self::ProjectHome { project, .. } => SessionPaths::project_home(project),
        }
    }

    pub(super) fn session(&self) -> &str {
        match self {
            Self::Chat { session, .. } | Self::ProjectHome { session, .. } => session,
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, PaneState, PaneTypeId, Params};

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::THREAD_ID;

    type Saved = (&'static str, &'static str, Option<&'static str>);

    const CASES: [(Saved, Option<&str>); 5] = [
        (
            (TERMINAL, THREAD_ID, Some("s1")),
            Some("/v1/threads/x/terminals"),
        ),
        (
            (TERMINAL, PROJECT_ID, Some("s1")),
            Some("/v1/spaces/x/terminals"),
        ),
        ((TERMINAL, "other", Some("s1")), None),
        ((TERMINAL, THREAD_ID, None), None),
        (("core.editor", THREAD_ID, Some("s1")), None),
    ];

    fn pane(
        kind: &str,
        key: &str,
        session: Option<&str>,
    ) -> PaneInstance {
        let state = serde_json::json!({ SESSION_KEY: session });
        PaneInstance {
            pane_id: PaneId::new("t1").unwrap(),
            type_id: PaneTypeId::new(kind).unwrap(),
            params: Params::default().with(key, "x").unwrap(),
            state: PaneState::new(state).unwrap(),
        }
    }

    #[test]
    fn only_a_saved_terminal_with_an_owner_left_a_session_behind() {
        for (saved, route) in CASES {
            let found = PrunedSession::of(&pane(saved.0, saved.1, saved.2));
            let paths = found.as_ref().map(|found| found.paths().unwrap());
            let path = paths.as_ref().map(SessionPaths::create_path);
            assert_eq!(path, route, "{saved:?}");
        }
    }

    #[test]
    fn a_terminal_of_a_row_s_page_is_ended_under_the_row() {
        let params = Params::default()
            .with("folderId", "f1")
            .and_then(|params| params.with("spaceId", "p1"))
            .unwrap();
        let pane = PaneInstance {
            pane_id: PaneId::new("t1").unwrap(),
            type_id: PaneTypeId::new(TERMINAL).unwrap(),
            params,
            state: PaneState::new(serde_json::json!({"sessionId": "s1"})).unwrap(),
        };
        let ended = PrunedSession::of(&pane).and_then(|left| left.paths().ok());
        let wanted = SessionPaths::of("row:p1:f1").unwrap();
        assert_eq!(ended, Some(wanted));
    }
}
