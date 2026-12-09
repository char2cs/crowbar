use crate::frame::mode::Mode;
use crate::shell::Focus;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Scope {
    Window,
    Chat,
}

impl Scope {
    pub fn modes(self) -> &'static [Mode] {
        match self {
            Self::Window => &[Mode::Chats, Mode::Files, Mode::Changes],
            Self::Chat => &[Mode::Files, Mode::Changes],
        }
    }

    fn home(self) -> Mode {
        match self {
            Self::Window => Mode::Chats,
            Self::Chat => Mode::Files,
        }
    }

    pub fn is_available(
        self,
        mode: Mode,
        focus: Focus,
    ) -> bool {
        self.modes().contains(&mode) && (mode == self.home() || mode.is_available(focus))
    }

    pub fn is_listed(
        self,
        mode: Mode,
        focus: Focus,
    ) -> bool {
        self.modes().contains(&mode) && mode.is_listed(focus)
    }

    #[must_use]
    pub fn shown(
        self,
        chosen: Mode,
        focus: Focus,
    ) -> Mode {
        if self.is_available(chosen, focus) {
            return chosen;
        }
        self.home()
    }

    pub fn is_window_wide(self) -> bool {
        self == Self::Window
    }

    pub fn peeks_in_a_narrow_window(self) -> bool {
        self == Self::Chat
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_chat_lists_only_its_own_modes_and_a_window_lists_them_all() {
        let cases = [
            (
                Scope::Window,
                Focus::Repository,
                vec![Mode::Chats, Mode::Files, Mode::Changes],
            ),
            (
                Scope::Window,
                Focus::Workspace,
                vec![Mode::Chats, Mode::Files],
            ),
            (
                Scope::Chat,
                Focus::Repository,
                vec![Mode::Files, Mode::Changes],
            ),
            (Scope::Chat, Focus::Workspace, vec![Mode::Files]),
        ];
        for (scope, focus, expected) in cases {
            let listed: Vec<Mode> = scope
                .modes()
                .iter()
                .copied()
                .filter(|mode| scope.is_listed(*mode, focus))
                .collect();
            assert_eq!(listed, expected, "{scope:?} with {focus:?}");
        }
    }

    #[test]
    fn availability_follows_the_focused_workspace_inside_the_scope() {
        let cases = [
            (Scope::Window, Mode::Chats, Focus::Nothing, true),
            (Scope::Window, Mode::Files, Focus::Nothing, false),
            (Scope::Window, Mode::Changes, Focus::Repository, true),
            (Scope::Chat, Mode::Chats, Focus::Repository, false),
            (Scope::Chat, Mode::Files, Focus::Nothing, true),
            (Scope::Chat, Mode::Changes, Focus::Workspace, false),
            (Scope::Chat, Mode::Changes, Focus::Repository, true),
        ];
        for (scope, mode, focus, expected) in cases {
            assert_eq!(
                scope.is_available(mode, focus),
                expected,
                "{scope:?}: {mode:?} with {focus:?}"
            );
        }
    }

    #[test]
    fn an_unavailable_choice_falls_back_to_the_first_mode_of_the_scope() {
        let cases = [
            (Scope::Window, Mode::Changes, Focus::Nothing, Mode::Chats),
            (
                Scope::Window,
                Mode::Changes,
                Focus::Repository,
                Mode::Changes,
            ),
            (Scope::Chat, Mode::Chats, Focus::Repository, Mode::Files),
            (Scope::Chat, Mode::Changes, Focus::Workspace, Mode::Files),
            (Scope::Chat, Mode::Changes, Focus::Repository, Mode::Changes),
        ];
        for (scope, chosen, focus, expected) in cases {
            assert_eq!(
                scope.shown(chosen, focus),
                expected,
                "{scope:?}: {chosen:?} with {focus:?}"
            );
        }
    }

    #[test]
    fn only_a_window_reaches_past_its_chat_and_only_a_chat_peeks_when_narrow() {
        let found = [Scope::Window, Scope::Chat]
            .map(|scope| (scope.is_window_wide(), scope.peeks_in_a_narrow_window()));
        assert_eq!(found, [(true, false), (false, true)]);
    }
}
