use crate::extensions::declaration::views::entry_view::EntryView;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::runtime::host::host_extensions::HostExtensions;
use crate::extensions::runtime::lifecycle::registry::installed::Installed;

#[derive(Debug, Default)]
pub(crate) struct Retired(Vec<EntryView>);

impl Retired {
    pub(super) fn keep(
        &mut self,
        gone: Vec<EntryView>,
        current: &[EntryView],
    ) {
        let left = |entry: &EntryView| current.iter().all(|held| held.id != entry.id);
        for entry in gone.into_iter().filter(left) {
            self.forget(&entry.id);
            self.0.push(entry);
        }
    }

    pub(super) fn forget(
        &mut self,
        id: &str,
    ) {
        self.0.retain(|held| held.id != id);
    }

    pub(super) fn drop_uninstalled(
        &mut self,
        records: &[RecordView],
    ) {
        let installed = |held: &EntryView| records.iter().any(|record| record.id == held.id);
        self.0.retain(installed);
    }

    fn listing(
        &self,
        row: &Row,
        current: &[EntryView],
    ) -> Installed {
        let named = |entry: &&EntryView| entry.id == row.id;
        if let Some(entry) = current.iter().find(named) {
            return Installed::Declared(named_as(entry.clone(), row));
        }
        let bare = EntryView {
            id: row.id.clone(),
            name: row.name.clone(),
            ..EntryView::default()
        };
        let Some(retired) = self.0.iter().find(named) else {
            return Installed::Unread(bare);
        };
        Installed::Declared(EntryView {
            settings: retired.settings.clone(),
            settings_page: retired.settings_page.clone(),
            ..bare
        })
    }
}

fn named_as(
    entry: EntryView,
    row: &Row,
) -> EntryView {
    EntryView {
        name: row.name.clone(),
        ..entry
    }
}

impl HostExtensions {
    pub(crate) fn installed(&self) -> Vec<Installed> {
        let held = self.held();
        let rows = held.rows();
        rows.iter()
            .map(|row| held.retired.listing(row, &held.entries))
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    fn entry(id: &str) -> EntryView {
        let declared = json!({"id": id, "settingsPage": "ui/s.html", "slots": ["row.badges"]});
        serde_json::from_value(declared).unwrap()
    }

    fn row(id: &str) -> Row {
        let record = json!({"id": id, "desired": "disabled", "state": "off", "name": "N"});
        Row::of(
            &serde_json::from_value(record).unwrap(),
            None,
            Vec::new(),
            None,
        )
    }

    fn page_of(installed: &Installed) -> (&'static str, &str, usize) {
        match installed {
            Installed::Declared(entry) => ("declared", &entry.settings_page, entry.slots.len()),
            Installed::Unread(entry) => ("unread", &entry.settings_page, entry.slots.len()),
        }
    }

    #[test]
    fn a_retired_extension_keeps_only_its_settings_until_it_is_forgotten() {
        let mut retired = Retired::default();
        retired.keep(vec![entry("dw"), entry("git")], &[entry("git")]);
        retired.keep(vec![entry("ab")], &[]);
        retired.forget("ab");
        let listed = |retired: &Retired, id: &str| {
            let installed = retired.listing(&row(id), &[]);
            let (kind, page, slots) = page_of(&installed);
            (kind, page.to_owned(), slots)
        };
        assert_eq!(
            listed(&retired, "dw"),
            ("declared", "ui/s.html".to_owned(), 0)
        );
        assert_eq!(listed(&retired, "git"), ("unread", String::new(), 0));
        retired.drop_uninstalled(&[]);
        assert_eq!(listed(&retired, "dw"), ("unread", String::new(), 0));
    }
}
