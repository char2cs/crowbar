use layout::Command;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Closing {
    Panes(Vec<Command>),
    Departed(Vec<Command>),
    Withdrawn(Vec<Command>),
    Rescue(Vec<Command>),
    Window,
    Quit,
}

impl Closing {
    pub(crate) fn commands(&self) -> &[Command] {
        match self {
            Self::Panes(commands)
            | Self::Departed(commands)
            | Self::Withdrawn(commands)
            | Self::Rescue(commands) => commands,
            Self::Window | Self::Quit => &[],
        }
    }
}

#[cfg(test)]
mod tests {
    use layout::TabId;

    use super::*;

    #[test]
    fn closing_the_window_or_the_app_carries_no_layout_command() {
        let close = vec![Command::CloseTab { tab: TabId(1) }];
        let cases = [
            (Closing::Panes(close.clone()), close.clone()),
            (Closing::Departed(close.clone()), close.clone()),
            (Closing::Withdrawn(close.clone()), close.clone()),
            (Closing::Rescue(close.clone()), close),
            (Closing::Window, Vec::new()),
            (Closing::Quit, Vec::new()),
        ];
        for (closing, commands) in cases {
            assert_eq!(closing.commands(), commands, "{closing:?}");
        }
    }
}
