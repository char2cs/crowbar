use serde::Deserialize;

use crate::model::live::held::entities::records::thread::last_turn::LastTurn;
use crate::model::live::held::entities::records::thread::thread_state::ThreadState;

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
    pub(crate) move_failed: String,
    pub(crate) live_runner_id: String,
    pub(crate) created_at: String,
}

impl ThreadRecord {
    pub(crate) fn is_running(&self) -> bool {
        self.state == Some(ThreadState::Running)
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

    fn in_state(state: Option<ThreadState>) -> ThreadRecord {
        ThreadRecord {
            state,
            ..ThreadRecord::default()
        }
    }
}
