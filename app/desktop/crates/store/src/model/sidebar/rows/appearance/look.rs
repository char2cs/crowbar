use daemonapi::Switch;
use sidebar::{Activity, Nesting, Titling};

use crate::model::live::FolderRecord;
use crate::model::sidebar::rows::forest::Tree;

pub(crate) const UNTITLED_CHAT: &str = "Untitled chat";

pub(crate) fn nesting_of(children: &[Tree]) -> Nesting {
    nesting_for(children.len())
}

fn nesting_for(children: usize) -> Nesting {
    if children == 0 {
        return Nesting::Leaf;
    }
    Nesting::Parent
}

pub(crate) fn title_of(title: &str) -> &str {
    if title.is_empty() {
        return UNTITLED_CHAT;
    }
    title
}

pub(crate) fn titling_of(title: &str) -> Titling {
    if title.is_empty() {
        return Titling::Provisional;
    }
    Titling::Final
}

pub(crate) fn activity_of(working: Switch) -> Activity {
    if working.is_on() {
        return Activity::Working;
    }
    Activity::Idle
}

pub(crate) fn label_of(folder: &FolderRecord) -> String {
    [&folder.style.label, &folder.name]
        .into_iter()
        .find(|text| !text.is_empty())
        .cloned()
        .unwrap_or_default()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn folder(
        label: &str,
        name: &str,
    ) -> FolderRecord {
        let mut folder = FolderRecord::default();
        folder.style.label = label.into();
        folder.name = name.into();
        folder
    }

    #[test]
    fn a_folder_reads_its_style_label_then_its_name() {
        let cases = [("feat", "old", "feat"), ("", "old", "old"), ("", "", "")];
        for (label, name, expected) in cases {
            assert_eq!(label_of(&folder(label, name)), expected, "{label}/{name}");
        }
    }

    #[test]
    fn titles_activity_and_nesting_read_from_the_record() {
        assert_eq!(title_of(""), UNTITLED_CHAT);
        assert_eq!(title_of("x"), "x");
        assert_eq!(titling_of(""), Titling::Provisional);
        assert_eq!(titling_of("x"), Titling::Final);
        assert_eq!(activity_of(Switch::On), Activity::Working);
        assert_eq!(activity_of(Switch::Off), Activity::Idle);
        assert_eq!(nesting_for(0), Nesting::Leaf);
        assert_eq!(nesting_for(2), Nesting::Parent);
    }
}
