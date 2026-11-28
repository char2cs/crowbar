use gpui::{Context, Window};
use sidebar::{Command, Editing, Intent, ProjectId};
use ui::Motion;

use crate::column::space_list::SpaceList;
use crate::panels::Outcome;
use crate::sidebar::Sidebar;

impl Sidebar {
    pub(crate) fn toggle_space_list(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.space_list.is_some() {
            self.close_space_list(cx);
            return;
        }
        if self.inline.is_some() {
            window.blur(cx);
        }
        let query = Self::new_query(cx);
        self.space_list = Some(SpaceList::opening(query, self.clock.now(), Motion::of(cx)));
        cx.notify();
    }

    pub(crate) fn close_space_list(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.space_list.take().is_none() {
            return;
        }
        if matches!(self.tree.editing(), Editing::RenamingProject(_)) {
            self.finish_edit(Outcome::Confirm, cx);
            self.finish_edit(Outcome::Cancel, cx);
        }
        self.tree_return.snap(0.0);
        self.tree_return
            .go_to(1.0, self.clock.now(), Motion::of(cx));
        cx.notify();
    }

    pub(crate) fn pick_space(
        &mut self,
        project: ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.close_space_list(cx);
        self.apply(Intent::Send(Command::SelectProject(project)), window, cx);
    }

    pub(crate) fn pick_from_list(
        &mut self,
        project: ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.slide.snap_to(project.clone());
        self.pick_space(project, window, cx);
    }

    pub(crate) fn import_repo_into(
        &mut self,
        project: ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.run_in_space((project, Command::ImportRepo), window, cx);
    }

    pub(crate) fn new_folder_in(
        &mut self,
        project: ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.run_in_space((project, Command::CreateFolder(None)), window, cx);
    }

    fn run_in_space(
        &mut self,
        (project, command): (ProjectId, Command),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.pick_from_list(project, window, cx);
        self.send(command, cx);
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::prelude::*;
    use crate::test_support::{context_press, press, shown};

    #[gpui::test]
    fn the_space_button_swaps_the_modes_and_tree_for_the_list_and_back(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::rich());
        assert_eq!(shown(cx), (false, true), "(list, tree)");
        press(cx, "space-button");
        assert_eq!(shown(cx), (true, false), "opened");
        press(cx, "space-button");
        assert_eq!(shown(cx), (false, true), "closed");
    }

    #[gpui::test]
    fn picking_a_space_selects_it_and_closes_the_list(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        press(cx, "space-button");
        press(cx, "space-row-website");
        let picked = Command::SelectProject(ProjectId::from("website"));
        assert_eq!(recorder.sent(), vec![picked]);
        assert_eq!(shown(cx), (false, true));
    }

    #[gpui::test]
    fn the_menu_acts_on_its_row_s_space(cx: &mut TestAppContext) {
        let selected = || Command::SelectProject(ProjectId::from("website"));
        let cases = [
            (2, vec![selected(), Command::ImportRepo]),
            (3, vec![selected(), Command::CreateFolder(None)]),
        ];
        for (entry, wanted) in cases {
            answer_menus_with(cx, Some(vec![entry]));
            let (recorder, _, cx) = open(&mut *cx, DemoShell::rich());
            press(cx, "space-button");
            context_press(cx, "space-row-website");
            assert_eq!(recorder.sent(), wanted, "entry {entry}");
            assert_eq!(shown(cx), (false, true), "entry {entry}: closed");
        }
    }

    #[gpui::test]
    fn closing_the_list_commits_the_name_typed_in_a_row(cx: &mut TestAppContext) {
        answer_menus_with(cx, Some(vec![0]));
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        press(cx, "space-button");
        context_press(cx, "space-row-website");
        cx.simulate_input("Atlas");
        press(cx, "space-button");
        let renamed = Command::RenameProject {
            project: ProjectId::from("website"),
            name: "Atlas".into(),
        };
        assert_eq!(recorder.sent(), vec![renamed]);
        assert!(sidebar.read_with(cx, |this, _| this.inline.is_none()));
    }

    #[gpui::test]
    fn opening_the_list_commits_a_name_being_typed_in_the_tree(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update_in(cx, |this, window, cx| {
            window.activate_window();
            this.apply(Intent::StartRename(RowId::from("chat")), window, cx);
        });
        cx.run_until_parked();
        cx.simulate_input("Fresh");
        press(cx, "space-button");
        let sent = recorder.sent();
        let renamed =
            matches!(sent.as_slice(), [Command::Rename { name, .. }] if name.contains("Fresh"));
        assert!(renamed, "{sent:?}");
        assert!(sidebar.read_with(cx, |this, _| this.inline.is_none()));
    }
}
