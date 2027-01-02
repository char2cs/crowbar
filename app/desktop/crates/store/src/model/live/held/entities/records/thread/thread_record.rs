use serde::Deserialize;

use crate::model::live::held::entities::records::thread::last_turn::LastTurn;
use crate::model::live::held::entities::records::thread::moving_to::MovingTo;
use crate::model::live::held::entities::records::thread::thread_state::ThreadState;
use crate::model::live::intents::Placing;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct ThreadRecord {
    pub(crate) thread: String,
    pub(crate) space_id: String,
    pub(crate) folder_id: String,
    pub(crate) parent_thread_id: String,
    pub(crate) order: i64,
    pub(crate) title: String,
    pub(crate) provider: String,
    pub(crate) state: Option<ThreadState>,
    pub(crate) asking: bool,
    pub(crate) last_turn: LastTurn,
    pub(crate) pending_move: String,
    pub(crate) moving_to: Option<MovingTo>,
    pub(crate) move_failed: String,
    pub(crate) live_runner_id: String,
    pub(crate) created_at: String,
}

impl ThreadRecord {
    pub(crate) fn is_running(&self) -> bool {
        self.state == Some(ThreadState::Running)
    }

    pub(crate) fn has_no_turn(&self) -> Option<bool> {
        if !self.last_turn.id.is_empty() {
            return Some(false);
        }
        (self.state == Some(ThreadState::Ready)).then_some(true)
    }

    pub(crate) fn parent(&self) -> &str {
        if self.parent_thread_id.is_empty() {
            return &self.folder_id;
        }
        &self.parent_thread_id
    }

    pub(crate) fn destination(
        &self,
        has_thread: &dyn Fn(&str) -> bool,
    ) -> Option<Placing> {
        let to = self.moving_to.as_ref()?;
        let parent = to.parent(has_thread);
        Some(Placing {
            row: self.thread.clone(),
            under: parent.to_owned(),
            parent: parent.to_owned(),
            index: to.order,
            following: to.following.clone(),
        })
    }

    pub(crate) fn is_moving(&self) -> bool {
        self.moving_to.is_some() || !self.pending_move.is_empty()
    }

    pub(crate) fn stay(&mut self) {
        self.moving_to = None;
        self.pending_move.clear();
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_running_thread_is_running() {
        let cases = [
            (None, false),
            (Some(ThreadState::Pending), false),
            (Some(ThreadState::Ready), false),
            (Some(ThreadState::Running), true),
            (Some(ThreadState::Failed), false),
        ];
        for (state, running) in cases {
            assert_eq!(in_state(state).is_running(), running, "{state:?}");
        }
    }

    #[test]
    fn a_thread_has_no_turn_only_once_it_is_ready_without_one() {
        const CASES: [(&str, Option<bool>); 5] = [
            ("{}", None),
            (r#"{"state":"pending"}"#, None),
            (r#"{"state":"running"}"#, None),
            (r#"{"state":"ready"}"#, Some(true)),
            (r#"{"state":"running","lastTurn":{"id":"t"}}"#, Some(false)),
        ];
        for (json, empty) in CASES {
            let thread = serde_json::from_str::<ThreadRecord>(json).unwrap();
            assert_eq!(thread.has_no_turn(), empty, "{json}");
        }
    }

    #[test]
    fn a_thread_moves_until_it_is_to_stay() {
        const CASES: [(&str, bool); 4] = [
            ("{}", false),
            (r#"{"movingTo":{"order":0}}"#, true),
            (r#"{"movingTo":{"folderId":"f","order":0}}"#, true),
            (r#"{"pendingMove":"wt"}"#, true),
        ];
        for (json, moves) in CASES {
            let mut thread = serde_json::from_str::<ThreadRecord>(json).unwrap();
            assert_eq!(thread.is_moving(), moves, "{json}");
            thread.stay();
            assert!(!thread.is_moving(), "{json}");
        }
    }

    fn in_state(state: Option<ThreadState>) -> ThreadRecord {
        ThreadRecord {
            state,
            ..ThreadRecord::default()
        }
    }
}
