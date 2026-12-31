use sheet::{Entry, Group, Role};
use webview::MenuEntry;

const STEP: char = '/';

pub(crate) fn groups(entries: &[MenuEntry]) -> Vec<Group<Entry>> {
    groups_at("", entries)
}

pub(crate) fn path_of(entry: &str) -> Option<Vec<usize>> {
    entry.split(STEP).map(|step| step.parse().ok()).collect()
}

fn groups_at(
    above: &str,
    entries: &[MenuEntry],
) -> Vec<Group<Entry>> {
    let entries: Vec<_> = entries.iter().enumerate().collect();
    let parts = entries.split(|(_, entry)| matches!(entry, MenuEntry::Separator));
    let shown = parts.map(|part| {
        let part = part.iter();
        part.filter_map(|(nth, entry)| entry_at(format!("{above}{nth}"), entry))
            .collect::<Vec<_>>()
    });
    let shown = shown.filter(|entries| !entries.is_empty());
    shown
        .map(|entries| Group {
            title: None,
            entries,
        })
        .collect()
}

fn entry_at(
    id: String,
    entry: &MenuEntry,
) -> Option<Entry> {
    let (label, enabled, detail, groups) = match entry {
        MenuEntry::Item {
            label,
            enabled,
            tooltip,
            ..
        } => (label, *enabled, tooltip.clone(), Vec::new()),
        MenuEntry::Submenu {
            label,
            enabled,
            entries,
        } => {
            let below = groups_at(&format!("{id}{STEP}"), entries);
            (label, *enabled, None, below)
        },
        MenuEntry::Separator => return None,
    };
    Some(Entry {
        id,
        title: label.clone(),
        detail,
        icon: None,
        role: Role::Plain,
        enabled,
        groups,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    fn item(label: &str) -> MenuEntry {
        MenuEntry::Item {
            label: label.to_owned(),
            enabled: true,
            checked: false,
            tooltip: None,
        }
    }

    #[test]
    fn a_pick_leads_back_to_the_page_s_own_entry() {
        let more = MenuEntry::Submenu {
            label: "More".to_owned(),
            enabled: true,
            entries: vec![item("Discard"), MenuEntry::Separator, item("Stash")],
        };
        let shown = groups(&[item("Open"), MenuEntry::Separator, more]);
        assert_eq!(shown.len(), 2, "a line parts two groups");
        assert_eq!(path_of(&shown[0].entries[0].id), Some(vec![0]));
        let stash = &shown[1].entries[0].groups[1].entries[0];
        assert_eq!(stash.title, "Stash");
        assert_eq!(path_of(&stash.id), Some(vec![2, 2]));
        assert_eq!(path_of("elsewhere"), None);
    }
}
