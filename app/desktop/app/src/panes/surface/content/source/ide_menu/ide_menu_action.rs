use keymap::ShellCommand;
use ui::IconName;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum IdeMenuAction {
    OpenFile,
    NewFile,
    Terminal,
    Browser,
    ReopenClosed,
}

impl IdeMenuAction {
    pub(crate) fn command(self) -> ShellCommand {
        match self {
            Self::OpenFile => ShellCommand::OpenFile,
            Self::NewFile => ShellCommand::NewFile,
            Self::Terminal => ShellCommand::NewTerminal,
            Self::Browser => ShellCommand::NewBrowser,
            Self::ReopenClosed => ShellCommand::ReopenClosedTab,
        }
    }

    pub(crate) fn label(self) -> &'static str {
        match self {
            Self::OpenFile => "Open file",
            Self::NewFile => "New file",
            Self::Terminal => "Terminal",
            Self::Browser => "Browser",
            Self::ReopenClosed => "Reopen closed tab",
        }
    }

    pub(crate) fn icon(self) -> IconName {
        match self {
            Self::OpenFile => IconName::MagnifyingGlass,
            Self::NewFile => IconName::FilePlus,
            Self::Terminal => IconName::TerminalWindow,
            Self::Browser => IconName::Globe,
            Self::ReopenClosed => IconName::ArrowUUpLeft,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Row = (IdeMenuAction, &'static str, IconName, ShellCommand);

    #[test]
    fn each_row_has_its_label_glyph_and_command() {
        const CASES: [Row; 5] = [
            (
                IdeMenuAction::OpenFile,
                "Open file",
                IconName::MagnifyingGlass,
                ShellCommand::OpenFile,
            ),
            (
                IdeMenuAction::NewFile,
                "New file",
                IconName::FilePlus,
                ShellCommand::NewFile,
            ),
            (
                IdeMenuAction::Terminal,
                "Terminal",
                IconName::TerminalWindow,
                ShellCommand::NewTerminal,
            ),
            (
                IdeMenuAction::Browser,
                "Browser",
                IconName::Globe,
                ShellCommand::NewBrowser,
            ),
            (
                IdeMenuAction::ReopenClosed,
                "Reopen closed tab",
                IconName::ArrowUUpLeft,
                ShellCommand::ReopenClosedTab,
            ),
        ];
        for (action, label, icon, command) in CASES {
            let row = (action.label(), action.icon(), action.command());
            assert_eq!(row, (label, icon, command), "{action:?}");
        }
    }
}
