use crate::extensions::declaration::views::placement::contributions_view::ContributionsView;
use crate::extensions::declaration::views::settings_page::list_view::ListView;
use crate::extensions::runtime::follow::handshake::snapshot::Snapshot;
use crate::model::live::{FolderRecord, FolderStyle, HostSlot, State};
use crate::store::Store;

impl Store {
    pub fn list_extension_folder(
        &self,
        (project, folder): (&str, &str),
        (contributions, records): (&str, &str),
    ) {
        let record = folder_record((project, folder));
        self.hub
            .edit(|state| put(state, (record.clone(), (contributions, records))));
    }
}

fn folder_record((space, folder): (&str, &str)) -> FolderRecord {
    let style = FolderStyle {
        label: folder.to_owned(),
        ..FolderStyle::default()
    };
    FolderRecord {
        id: folder.to_owned(),
        space_id: space.to_owned(),
        style,
        ..FolderRecord::default()
    }
}

fn put(
    state: &mut State,
    (record, registry): (FolderRecord, (&str, &str)),
) {
    if let Some(host) = state.hosts.first_mut() {
        host.store.folders.put(&record.id.clone(), 1, record);
        seed(host, registry);
    }
}

fn seed(
    host: &HostSlot,
    (contributions, records): (&str, &str),
) {
    let (Ok(contributions), Ok(list)) = (
        serde_json::from_str::<ContributionsView>(contributions),
        serde_json::from_str::<ListView>(records),
    ) else {
        return;
    };
    host.extensions.held().load(Snapshot {
        contributions,
        records: list.extensions,
        safe_mode: list.safe_mode,
        grants: Vec::new(),
        settings: Vec::new(),
    });
}

#[cfg(test)]
mod tests {
    use sidebar::RowId;

    use crate::extensions::RowOpening;
    use crate::test_support::local_store;

    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","modals":[{"id":"m","title":"M","entry":"m.html"}],"#,
        r#""actions":[{"id":"git.m","surface":"row","opens":{"modal":"m"}}]}]}"#,
    );
    const RECORDS: &str = r#"{"extensions":[{"id":"git","desired":"enabled","state":"running"}],"safeMode":{"active":false,"blamed":[]}}"#;

    #[tokio::test]
    async fn a_seeded_folder_and_registry_answer_a_click_with_the_declared_modal() {
        let data = local_store(1);
        data.list_projects(&["p"]);
        data.list_extension_folder(("p", "f"), (CONTRIBUTIONS, RECORDS));
        let opening = data
            .commands()
            .row_opening((&RowId::from("f"), "git", "git.m"));
        assert!(matches!(opening, Ok(RowOpening::Modal(_))), "{opening:?}");
    }
}
