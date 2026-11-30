use sidebar::{Intent, ProjectId};

use crate::overlays::MenuEntry;

pub(crate) fn space_menu(project: &ProjectId) -> Vec<MenuEntry> {
    let id = || project.clone();
    vec![
        MenuEntry::action("Rename", Intent::RenameSpace(id())),
        MenuEntry::action("Change icon…", Intent::ChangeSpaceIcon(id())),
        MenuEntry::action("Import a Repo…", Intent::ImportRepoInto(id())),
        MenuEntry::action("New Folder", Intent::NewFolderIn(id())),
        MenuEntry::Separator,
        MenuEntry::action("Delete Space…", Intent::RequestProjectRemoval(id())),
    ]
}

pub(super) fn changes_icon(entry: &MenuEntry) -> bool {
    matches!(
        entry,
        MenuEntry::Action {
            intent: Intent::ChangeSpaceIcon(_),
            ..
        }
    )
}

#[cfg(test)]
mod tests {
    use sidebar::{Command, SpaceIcon};

    use super::*;
    use crate::test_support::prelude::*;

    #[test]
    fn a_space_offers_its_five_actions() {
        let entries = space_menu(&ProjectId::from("p"));
        let labels: Vec<&str> = entries
            .iter()
            .map(|entry| match entry {
                MenuEntry::Action { label, .. }
                | MenuEntry::Submenu { label, .. }
                | MenuEntry::Unavailable { label } => label,
                MenuEntry::Separator => "-",
            })
            .collect();
        let wanted = [
            "Rename",
            "Change icon…",
            "Import a Repo…",
            "New Folder",
            "-",
            "Delete Space…",
        ];
        assert_eq!(labels, wanted);
    }

    #[gpui::test]
    fn a_space_whose_host_takes_no_icon_is_not_offered_one(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let unserved = Command::SetSpaceIcon {
            project: ProjectId::from("inv"),
            icon: SpaceIcon::Default,
        };
        let (_, sidebar, cx) = open(cx, DemoShell::reference().refusing(unserved));
        sidebar.update_in(cx, |this, window, cx| {
            let at = point(px(10.0), px(10.0));
            this.open_space_menu((&ProjectId::from("inv"), at), window, cx);
        });
        let labels: Vec<_> = popped
            .borrow()
            .iter()
            .map(|request| menu_labels(&request.entries))
            .collect();
        let wanted = [
            "Rename",
            "Import a Repo…",
            "New Folder",
            "-",
            "Delete Space…",
        ];
        assert_eq!(labels, [wanted]);
    }
}
