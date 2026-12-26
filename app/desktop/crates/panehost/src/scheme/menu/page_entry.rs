use serde::Deserialize;
use webview::MenuEntry;

#[derive(Debug, Deserialize)]
#[serde(tag = "kind", rename_all = "lowercase")]
pub(crate) enum PageEntry {
    Item {
        label: String,
        enabled: bool,
        #[serde(default)]
        id: Option<String>,
    },
    Submenu {
        label: String,
        enabled: bool,
        entries: Vec<PageEntry>,
    },
    Separator,
}

impl PageEntry {
    pub(crate) fn all_items_declared(
        entries: &[Self],
        declared: &dyn Fn(&str) -> bool,
    ) -> bool {
        entries.iter().all(|entry| match entry {
            Self::Item { id, .. } => id.as_deref().is_some_and(declared),
            Self::Submenu { entries, .. } => Self::all_items_declared(entries, declared),
            Self::Separator => true,
        })
    }

    pub(crate) fn into_menu(self) -> MenuEntry {
        match self {
            Self::Item { label, enabled, .. } => MenuEntry::Item {
                label,
                enabled,
                checked: false,
                tooltip: None,
            },
            Self::Submenu {
                label,
                enabled,
                entries,
            } => MenuEntry::Submenu {
                label,
                enabled,
                entries: entries.into_iter().map(Self::into_menu).collect(),
            },
            Self::Separator => MenuEntry::Separator,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_page_s_entries_become_plain_menu_entries_without_checks() {
        let page = r#"[{"kind":"item","label":"Delete","enabled":false},{"kind":"separator"},{"kind":"submenu","label":"Align","enabled":true,"entries":[{"kind":"item","label":"Left","enabled":true}]}]"#;
        let entries: Vec<PageEntry> = serde_json::from_str(page).unwrap();
        let menu: Vec<MenuEntry> = entries.into_iter().map(PageEntry::into_menu).collect();
        let item = |label: &str, enabled| MenuEntry::Item {
            label: label.into(),
            enabled,
            checked: false,
            tooltip: None,
        };
        let align = MenuEntry::Submenu {
            label: "Align".into(),
            enabled: true,
            entries: vec![item("Left", true)],
        };
        assert_eq!(menu, [item("Delete", false), MenuEntry::Separator, align]);
    }

    type Declares = fn(&str) -> bool;
    type Case = (Vec<PageEntry>, Declares, bool);

    const LOCK: &str = "git.lock";
    const UNLOCK: &str = "git.unlock";

    fn item(id: Option<&str>) -> PageEntry {
        PageEntry::Item {
            label: "Lock".into(),
            enabled: true,
            id: id.map(Into::into),
        }
    }

    fn nested(id: &str) -> PageEntry {
        PageEntry::Submenu {
            label: "More".into(),
            enabled: true,
            entries: vec![item(Some(id))],
        }
    }

    fn page() -> Vec<PageEntry> {
        vec![item(Some(LOCK)), nested(UNLOCK), PageEntry::Separator]
    }

    fn both(id: &str) -> bool {
        id == LOCK || id == UNLOCK
    }

    fn lock_only(id: &str) -> bool {
        id == LOCK
    }

    #[test]
    fn every_item_must_carry_an_id_the_extension_declared() {
        let cases: Vec<Case> = vec![
            (page(), both, true),
            (page(), lock_only, false),
            (vec![item(None)], both, false),
        ];
        for (index, (entries, declared, expected)) in cases.into_iter().enumerate() {
            let found = PageEntry::all_items_declared(&entries, &declared);
            assert_eq!(found, expected, "case {index}");
        }
    }
}
