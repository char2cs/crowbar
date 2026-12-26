use crate::extensions::declaration::declared::surface::sidebar_decl::SidebarDecl;
use crate::extensions::declaration::views::entry_view::EntryView;
use crate::extensions::declaration::views::row::Row;

#[derive(Debug, Clone, PartialEq)]
pub struct SidebarPanelView {
    pub extension: String,
    pub id: String,
    pub title: String,
    pub icon: String,
    pub entry: String,
    pub when: String,
}

impl SidebarPanelView {
    fn of(
        extension: &str,
        decl: &SidebarDecl,
    ) -> Self {
        Self {
            extension: extension.to_owned(),
            id: decl.id.clone(),
            title: decl.title.clone(),
            icon: decl.icon.clone(),
            entry: decl.entry.clone(),
            when: decl.when.clone(),
        }
    }

    pub fn listed(
        rows: &[Row],
        entries: &[EntryView],
    ) -> Vec<Self> {
        entries
            .iter()
            .filter(|entry| entry.enabled_in(rows))
            .flat_map(|entry| entry.sidebars.iter().map(|decl| Self::of(&entry.id, decl)))
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const ENTRIES: &str = r#"[
        {"id":"git","sidebars":[{"id":"changes","title":"Changes","icon":"i","entry":"c.html"}]},
        {"id":"dw","sidebars":[{"id":"flows","title":"Flows","icon":"j","entry":"f.html"}]},
        {"id":"plain"}
    ]"#;

    fn rows(desired: [&str; 2]) -> Vec<Row> {
        let record = |id: &str, desired: &str| {
            serde_json::from_value(serde_json::json!({
                "id": id, "desired": desired, "state": "running", "version": "1"
            }))
            .unwrap()
        };
        [("git", desired[0]), ("dw", desired[1])]
            .iter()
            .map(|(id, desired)| Row::of(&record(id, desired), None, Vec::new(), None))
            .collect()
    }

    #[test]
    fn only_the_enabled_extensions_list_their_panels_in_the_registrys_order() {
        let entries: Vec<EntryView> = serde_json::from_str(ENTRIES).unwrap();
        let cases = [
            (["enabled", "enabled"], vec!["git:changes", "dw:flows"]),
            (["disabled", "enabled"], vec!["dw:flows"]),
            (["disabled", "disabled"], vec![]),
        ];
        for (desired, expected) in cases {
            let listed = SidebarPanelView::listed(&rows(desired), &entries);
            let named: Vec<String> = listed
                .iter()
                .map(|view| format!("{}:{}", view.extension, view.id))
                .collect();
            assert_eq!(named, expected, "{desired:?}");
        }
    }

    #[test]
    fn a_panel_carries_its_declaration() {
        let entries: Vec<EntryView> = serde_json::from_str(ENTRIES).unwrap();
        let listed = SidebarPanelView::listed(&rows(["enabled", "disabled"]), &entries);
        let view = listed.first().unwrap();
        assert_eq!(
            (view.title.as_str(), view.icon.as_str(), view.entry.as_str()),
            ("Changes", "i", "c.html")
        );
    }
}
