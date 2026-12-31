mod approval;
mod following;
mod hearing;
mod opening;
#[cfg(test)]
pub(crate) mod test_support;

use std::rc::Rc;

use store::Outcome;

use crate::phone::panel::settings::settings_panel::SettingsPanel;
use crate::phone::panel::theme::theme_panel::ThemePanel;
use crate::phone::shown::ports::Ports;

#[derive(Debug)]
pub(crate) struct Panels {
    settings: SettingsPanel,
    theme: ThemePanel,
    approval: Option<String>,
}

impl Panels {
    pub(crate) fn new(ports: &Ports) -> Self {
        let (source, voice) = (ports.settings.clone(), &ports.voice);
        let backend = Rc::clone(&source.settings);
        Self {
            settings: SettingsPanel::new(source, Rc::clone(voice)),
            theme: ThemePanel::new(backend, Rc::clone(voice)),
            approval: None,
        }
    }

    pub(crate) fn settings_took(
        &mut self,
        outcome: &Outcome,
    ) -> bool {
        self.settings.hear_outcome(outcome)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use store::Outcome;

    use crate::phone::shown::phone_view::panels::test_support::{SETTINGS_KEY, at_home};

    #[gpui::test]
    fn a_refused_setting_is_told_in_its_row_and_not_twice(cx: &mut TestAppContext) {
        const PAGE: &str = r#"{"kind":"press","id":"root:appearance/open"}"#;
        const SIZE: &str =
            r#"{"kind":"set","id":"row:uiFontSize/value","value":{"kind":"number","number":20}}"#;
        let refused = || Outcome::Failed("The computer is busy".to_owned());
        let mut opened = at_home(cx);
        opened.tell(SETTINGS_KEY);
        opened.tell(PAGE);
        opened.tell(SIZE);
        opened.send(refused());
        assert_eq!(opened.problem(), None);
        opened.send(refused());
        assert!(opened.problem().is_some());
    }
}
