use protocol::PaneId;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub enum Keyboard {
    #[default]
    Pane,
    Panel(PaneId),
    Shell,
}

impl Keyboard {
    pub(crate) fn page<'a>(
        &'a self,
        focused: Option<&'a PaneId>,
    ) -> Option<&'a PaneId> {
        match self {
            Self::Pane => focused,
            Self::Panel(panel) => Some(panel),
            Self::Shell => None,
        }
    }

    pub(crate) fn in_dialog(&self) -> Self {
        match self {
            Self::Shell => Self::Shell,
            Self::Pane | Self::Panel(_) => Self::Pane,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_page_has_the_keyboard_until_the_shell_asks_for_it() {
        assert_eq!(Keyboard::default(), Keyboard::Pane, "default");
    }

    type Case = (
        &'static str,
        &'static str,
        Option<&'static str>,
        &'static str,
    );

    const CASES: &[Case] = &[
        ("the focused pane's page", "pane", Some("focused"), "pane"),
        ("a panel's page", "panel", Some("panel"), "pane"),
        ("no page", "shell", None, "shell"),
    ];

    fn named(name: &str) -> Keyboard {
        match name {
            "pane" => Keyboard::Pane,
            "panel" => Keyboard::Panel(PaneId::new("panel").unwrap()),
            _ => Keyboard::Shell,
        }
    }

    #[test]
    fn a_dialog_borrows_the_keyboard_of_any_page() {
        let focused = PaneId::new("focused").unwrap();
        for &(name, holder, page, in_dialog) in CASES {
            let keyboard = named(holder);
            let held = keyboard.page(Some(&focused)).map(PaneId::as_str);
            assert_eq!(held, page, "{name}");
            assert_eq!(keyboard.in_dialog(), named(in_dialog), "{name}");
        }
    }
}
