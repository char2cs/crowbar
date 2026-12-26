use sidebar::Error;

use crate::SidebarCommands;
use crate::extensions::RowOpening;

impl SidebarCommands {
    pub fn row_opening(
        &self,
        (row, extension, action): (&sidebar::RowId, &str, &str),
    ) -> Result<RowOpening, Error> {
        self.hub.read(|state| {
            crate::model::sidebar::plan::row_action::opening(state, (row, extension, action))
        })
    }

    pub fn modal_gone(
        &self,
        (host, extension): (&str, &str),
    ) -> Option<String> {
        self.hub.read(|state| {
            crate::extensions::declaration::modal::modal_gone::reason(state, (host, extension))
        })
    }
}

#[cfg(all(test, feature = "fake"))]
mod tests {
    use crate::model::live::Follower;
    use sidebar::RowId;

    use crate::extensions::RowOpening;
    use crate::test_support::local_store;

    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","modals":[{"id":"m","title":"M","entry":"m.html"}],"#,
        r#""actions":[{"id":"git.m","surface":"row","opens":{"modal":"m"}}]}]}"#,
    );

    fn records(state: &str) -> String {
        format!(
            r#"{{"extensions":[{{"id":"git","desired":"enabled","state":"{state}"}}],"safeMode":{{"active":false,"blamed":[]}}}}"#
        )
    }

    fn observe(state: &str) -> (bool, Option<String>) {
        let data = local_store(1);
        data.list_projects(&["p"]);
        data.list_extension_folder(("p", "f"), (CONTRIBUTIONS, &records(state)));
        let commands = data.commands(Follower::MAIN);
        let opening = commands.row_opening((&RowId::from("f"), "git", "git.m"));
        (
            matches!(opening, Ok(RowOpening::Modal(_))),
            commands.modal_gone(("local", "git")),
        )
    }

    #[tokio::test]
    async fn a_row_opens_its_declared_modal_until_the_extension_crashes() {
        assert_eq!(observe("running"), (true, None));
        assert_eq!(observe("crashed"), (true, Some("Git crashed".to_owned())));
    }
}
