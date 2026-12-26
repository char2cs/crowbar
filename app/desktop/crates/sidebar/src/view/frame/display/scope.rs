use crate::session::Focus;
use crate::session::PanelEntry;
use crate::view::frame::display::Mode;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Scope {
    Window,
    Chat,
}

impl Scope {
    pub fn listed(
        self,
        panels: &[PanelEntry],
    ) -> Vec<Mode> {
        let mut modes = Mode::listed(panels);
        modes.retain(|mode| self.holds(mode));
        modes
    }

    fn holds(
        self,
        mode: &Mode,
    ) -> bool {
        self == Self::Window || *mode != Mode::Chats
    }

    fn home(self) -> Mode {
        match self {
            Self::Window => Mode::Chats,
            Self::Chat => Mode::Files,
        }
    }

    pub fn is_available(
        self,
        mode: &Mode,
        offered: (Focus, &[PanelEntry]),
    ) -> bool {
        self.holds(mode) && (*mode == self.home() || mode.is_available(offered))
    }

    #[must_use]
    pub fn shown(
        self,
        chosen: &Mode,
        offered: (Focus, &[PanelEntry]),
    ) -> Mode {
        if self.is_available(chosen, offered) {
            return chosen.clone();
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
    use crate::view::frame::display::ExtensionPanel;

    fn changes() -> Mode {
        Mode::Extension(ExtensionPanel::new("git", "changes"))
    }

    fn enabled() -> Vec<PanelEntry> {
        vec![PanelEntry::new(
            ExtensionPanel::new("git", "changes"),
            "Changes",
            "git-branch",
            "ui/changes.html",
        )]
    }

    #[test]
    fn a_chat_lists_only_its_own_modes_and_a_window_lists_them_all() {
        let cases = [
            (Scope::Window, vec![Mode::Chats, Mode::Files, changes()]),
            (Scope::Chat, vec![Mode::Files, changes()]),
        ];
        for (scope, expected) in cases {
            assert_eq!(scope.listed(&enabled()), expected, "{scope:?}");
        }
    }

    #[test]
    fn availability_follows_the_focused_workspace_inside_the_scope() {
        let panels = enabled();
        let cases = [
            (Scope::Window, Mode::Chats, Focus::Nothing, true),
            (Scope::Window, Mode::Files, Focus::Nothing, false),
            (Scope::Window, changes(), Focus::Workspace, true),
            (Scope::Chat, Mode::Chats, Focus::Workspace, false),
            (Scope::Chat, Mode::Files, Focus::Nothing, true),
            (Scope::Chat, changes(), Focus::Workspace, true),
        ];
        for (scope, mode, focus, expected) in cases {
            assert_eq!(
                scope.is_available(&mode, (focus, &panels)),
                expected,
                "{scope:?}: {mode:?} with {focus:?}"
            );
        }
        assert!(
            !Scope::Chat.is_available(&changes(), (Focus::Workspace, &[])),
            "extension off"
        );
    }

    #[test]
    fn an_unavailable_choice_falls_back_to_the_first_mode_of_the_scope() {
        let panels = enabled();
        let cases = [
            (Scope::Window, changes(), Vec::new(), Mode::Chats),
            (Scope::Window, changes(), panels.clone(), changes()),
            (Scope::Chat, Mode::Chats, panels.clone(), Mode::Files),
            (Scope::Chat, changes(), Vec::new(), Mode::Files),
            (Scope::Chat, changes(), panels, changes()),
        ];
        for (scope, chosen, offered, expected) in cases {
            assert_eq!(
                scope.shown(&chosen, (Focus::Workspace, &offered)),
                expected,
                "{scope:?}: {chosen:?}"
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
