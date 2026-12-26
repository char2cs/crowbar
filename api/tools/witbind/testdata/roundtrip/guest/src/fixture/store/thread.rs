use crate::crowbar::extension::types::{ThreadInfo, ThreadSpec, ThreadState, TurnInfo, TurnStatus};

pub fn spec() -> ThreadSpec {
    ThreadSpec {
        space_id: "space-1".into(),
        folder: "fk".into(),
        prompt: Some("p".into()),
        provider: None,
    }
}

fn info(id: &str, state: ThreadState, status: TurnStatus) -> ThreadInfo {
    ThreadInfo {
        id: id.into(),
        space_id: "space-1".into(),
        folder_id: None,
        title: "T".into(),
        provider: "claude".into(),
        state,
        last_turn: Some(TurnInfo {
            id: format!("turn-{id}"),
            status,
            text: None,
        }),
        pending_move: None,
        move_failed: None,
    }
}

pub fn first() -> ThreadInfo {
    ThreadInfo {
        folder_id: Some("f".into()),
        pending_move: Some("pm".into()),
        last_turn: Some(TurnInfo {
            id: "turn-t1".into(),
            status: TurnStatus::Done,
            text: Some("x".into()),
        }),
        ..info("t1", ThreadState::Running, TurnStatus::Done)
    }
}

pub fn list() -> Vec<ThreadInfo> {
    vec![
        first(),
        ThreadInfo {
            move_failed: Some("bad".into()),
            ..info("t2", ThreadState::Pending, TurnStatus::Running)
        },
        info("t3", ThreadState::Ready, TurnStatus::Failed),
        ThreadInfo {
            last_turn: None,
            ..info("t4", ThreadState::Failed, TurnStatus::Cancelled)
        },
    ]
}
