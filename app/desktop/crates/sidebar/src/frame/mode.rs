use serde::{Deserialize, Serialize};

use crate::shell::Focus;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Default, Serialize, Deserialize)]
pub enum Mode {
    #[default]
    Chats,
    Files,
    Changes,
}

impl Mode {
    pub fn index(self) -> usize {
        match self {
            Self::Chats => 0,
            Self::Files => 1,
            Self::Changes => 2,
        }
    }

    pub(crate) fn is_available(
        self,
        focus: Focus,
    ) -> bool {
        match self {
            Self::Chats => true,
            Self::Files => focus != Focus::Nothing,
            Self::Changes => focus == Focus::Repository,
        }
    }

    pub(crate) fn is_listed(
        self,
        focus: Focus,
    ) -> bool {
        self != Self::Changes || focus != Focus::Workspace
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn availability_follows_the_focused_workspace() {
        let cases = [
            (Mode::Chats, Focus::Nothing, true),
            (Mode::Files, Focus::Nothing, false),
            (Mode::Files, Focus::Workspace, true),
            (Mode::Changes, Focus::Workspace, false),
            (Mode::Changes, Focus::Repository, true),
        ];
        for (mode, focus, expected) in cases {
            assert_eq!(
                mode.is_available(focus),
                expected,
                "{mode:?} with {focus:?}"
            );
        }
    }

    #[test]
    fn only_changes_is_hidden_and_only_for_a_workspace_without_a_repository() {
        let cases = [
            (Mode::Changes, Focus::Nothing, (true, false)),
            (Mode::Changes, Focus::Workspace, (false, false)),
            (Mode::Changes, Focus::Repository, (true, true)),
            (Mode::Files, Focus::Nothing, (true, false)),
        ];
        for (mode, focus, expected) in cases {
            let found = (mode.is_listed(focus), mode.is_available(focus));
            assert_eq!(found, expected, "{mode:?} with {focus:?}");
        }
    }
}
