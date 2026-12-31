pub mod composing;
pub mod hosts;
pub mod pages;

use std::rc::Rc;

use sidebar::{Command, Sink};
use stageview::SafeArea;
use threadview::{Extensions, Folders, Source};

use crate::phone::panel::settings::settings_source::SettingsSource;
use crate::phone::route::keeping::keeper::Keeper;
use crate::phone::shown::ports::composing::Composing;
use crate::phone::shown::ports::hosts::Hosts;
use crate::phone::shown::ports::pages::Pages;
use crate::phone::swift::said::problem::problem;
use crate::phone::swift::voice::Voice;

const FAILED: &str = "That did not work";

#[derive(Clone)]
pub struct Ports {
    pub places: Rc<dyn Source>,
    pub sink: Rc<dyn Sink>,
    pub extensions: Rc<dyn Extensions>,
    pub folders: Rc<dyn Folders>,
    pub hosts: Rc<dyn Hosts>,
    pub pages: Rc<dyn Pages>,
    pub composing: Rc<dyn Composing>,
    pub settings: SettingsSource,
    pub keeper: Rc<dyn Keeper>,
    pub voice: Rc<dyn Voice>,
    pub device: String,
    pub safe_area: SafeArea,
}

impl Ports {
    pub fn ask(
        &self,
        command: Command,
    ) {
        if let Err(error) = self.sink.dispatch(command) {
            self.fail(&error.to_string());
        }
    }

    pub fn fail(
        &self,
        reason: &str,
    ) {
        self.voice.say(&problem((FAILED, reason)));
    }
}

impl std::fmt::Debug for Ports {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter.debug_struct("Ports").finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{DemoShell, RowId};

    use super::*;
    use crate::phone::panel::settings::test_support::backend;
    use crate::phone::shown::test_support::desk::Desk;
    use crate::phone::shown::test_support::opened::ports;
    use crate::phone::shown::test_support::shelf::Shelf;
    use crate::phone::shown::test_support::spoken::Spoken;
    use crate::phone::shown::test_support::web::Web;

    #[test]
    fn a_wish_that_is_refused_is_said() {
        let (desk, spoken) = (
            Rc::new(Desk::of(DemoShell::reference())),
            Rc::new(Spoken::default()),
        );
        let web = Rc::new(Web::default());
        let shelf = Rc::new(Shelf::default());
        let ports = ports((&desk, &web), (&backend(), &shelf), Rc::clone(&spoken));
        let row = RowId::from("nobody");
        ports.ask(Command::CommitRemoval(row.clone()));
        assert_eq!(spoken.problem(), None);
        let name = "demo".to_owned();
        ports.ask(Command::Rename { row, name });
        let title = spoken.problem().map(|(title, _)| title);
        assert_eq!(title.as_deref(), Some(FAILED));
    }
}
