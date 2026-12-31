use std::rc::Rc;

use sidebar::{Command, Sink};
use threadview::{Extensions, Folders, Source};

use crate::phone::route::keeper::Keeper;
use crate::phone::shown::hosts::Hosts;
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
    pub keeper: Rc<dyn Keeper>,
    pub voice: Rc<dyn Voice>,
    pub device: String,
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
    use crate::phone::shown::test_support::desk::Desk;
    use crate::phone::shown::test_support::shelf::Shelf;
    use crate::phone::shown::test_support::spoken::Spoken;

    #[test]
    fn a_wish_that_is_refused_is_said() {
        let (desk, spoken) = (
            Rc::new(Desk::of(DemoShell::reference())),
            Rc::new(Spoken::default()),
        );
        let ports = Ports {
            places: Rc::clone(&desk) as _,
            sink: Rc::clone(&desk) as _,
            extensions: Rc::clone(&desk) as _,
            folders: Rc::clone(&desk) as _,
            hosts: desk,
            keeper: Rc::new(Shelf::default()),
            voice: Rc::clone(&spoken) as _,
            device: "phone".to_owned(),
        };
        let row = RowId::from("nobody");
        ports.ask(Command::CommitRemoval(row.clone()));
        assert_eq!(spoken.problem(), None);
        let name = "demo".to_owned();
        ports.ask(Command::Rename { row, name });
        let title = spoken.problem().map(|(title, _)| title);
        assert_eq!(title.as_deref(), Some(FAILED));
    }
}
