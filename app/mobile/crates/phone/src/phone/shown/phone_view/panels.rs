mod approval;
pub(crate) mod following;
mod hearing;
mod hosts;
mod opening;
#[cfg(test)]
pub(crate) mod test_support;

use std::rc::Rc;

use store::Outcome;

use crate::phone::panel::host::host_panel::HostPanel;
use crate::phone::panel::settings::settings_panel::SettingsPanel;
use crate::phone::panel::theme::kept::Kept;
use crate::phone::panel::theme::theme_panel::ThemePanel;
use crate::phone::shown::ports::Ports;

#[derive(Debug)]
pub(crate) struct Panels {
    settings: SettingsPanel,
    theme: ThemePanel,
    hosts: HostPanel,
    approval: Option<String>,
}

impl Panels {
    pub(crate) fn new(ports: &Ports) -> Self {
        let (source, voice) = (ports.settings.clone(), &ports.voice);
        let backend = Rc::clone(&source.settings);
        let records = Rc::clone(&source.records);
        let kept = Kept {
            settings: backend,
            places: Rc::clone(&ports.places),
            sink: Rc::clone(&ports.sink),
        };
        Self {
            settings: SettingsPanel::new(source, Rc::clone(voice)),
            theme: ThemePanel::new(kept, Rc::clone(voice)),
            hosts: HostPanel::new(records, Rc::clone(voice)),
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
    use settings::Key;
    use store::{Asked, Outcome};

    use crate::phone::shown::phone_view::panels::test_support::{SETTINGS_KEY, at_home};

    #[gpui::test]
    fn a_row_is_told_the_failure_of_its_own_command_and_of_no_other(cx: &mut TestAppContext) {
        const PAGE: &str = r#"{"kind":"press","id":"root:appearance/open"}"#;
        const SIZE: &str =
            r#"{"kind":"set","id":"row:uiFontSize/value","value":{"kind":"number","number":20}}"#;
        let failed = || Outcome::Failed("The computer is busy".to_owned());
        let mut opened = at_home(cx);
        opened.tell(SETTINGS_KEY);
        opened.tell(PAGE);
        opened.tell(SIZE);
        let asked = Asked::Setting(Key::new("uiFontSize"));
        opened.send(failed().answering(asked));
        assert_eq!(opened.problem(), None);
        opened.send(failed());
        assert!(opened.problem().is_some());
    }
}
