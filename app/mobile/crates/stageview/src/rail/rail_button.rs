use ui::IconName;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum RailButton {
    AddHost,
    Theme,
    Settings,
}

impl RailButton {
    pub(crate) fn id(self) -> &'static str {
        match self {
            Self::AddHost => "rail-add-host",
            Self::Theme => "rail-theme",
            Self::Settings => "rail-settings",
        }
    }

    pub(crate) fn face(self) -> (IconName, &'static str) {
        match self {
            Self::AddHost => (IconName::Plus, "Add host"),
            Self::Theme => (IconName::PaintBrush, "Theme"),
            Self::Settings => (IconName::Gear, "Settings"),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_button_says_what_it_opens() {
        const CASES: [(RailButton, &str, &str); 3] = [
            (RailButton::AddHost, "rail-add-host", "Add host"),
            (RailButton::Theme, "rail-theme", "Theme"),
            (RailButton::Settings, "rail-settings", "Settings"),
        ];
        for (button, id, name) in CASES {
            assert_eq!((button.id(), button.face().1), (id, name));
        }
    }
}
