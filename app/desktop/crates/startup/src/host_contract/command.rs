#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[non_exhaustive]
pub enum Command {
    OpenLog,
    Quit,
}

impl Command {
    pub(crate) fn label(self) -> &'static str {
        match self {
            Self::OpenLog => "Open log",
            Self::Quit => "Quit Crowbar",
        }
    }

    pub(crate) fn id(self) -> &'static str {
        match self {
            Self::OpenLog => "startup-open-log",
            Self::Quit => "startup-quit",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_command_has_its_own_label_and_id() {
        let (log, quit) = (Command::OpenLog, Command::Quit);
        assert!(log.label() != quit.label() && log.id() != quit.id());
    }
}
