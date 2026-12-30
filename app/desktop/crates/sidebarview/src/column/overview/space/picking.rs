use gpui::{Context, Window};
use sidebar::{Command, HitTarget, HostId, Intent, OwnerValues, ProjectId, RowId};
use slotview::SpaceAction;

use crate::sidebar::Sidebar;

pub(crate) type SpaceRef = (HostId, ProjectId);

impl Sidebar {
    pub(crate) fn pick_space(
        &mut self,
        project: ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.overview.is_some() {
            self.slide.snap_to(project.clone());
        }
        self.close_overview(cx);
        self.apply(Intent::Send(Command::SelectProject(project)), window, cx);
    }

    pub(in crate::column::overview) fn pick_listed(
        &mut self,
        space: SpaceRef,
        cx: &mut Context<'_, Self>,
    ) {
        if self.shows_space(&space) {
            self.close_overview(cx);
            return;
        }
        self.enter_space(space, cx);
    }

    pub(in crate::column::overview) fn pick_row(
        &mut self,
        space: SpaceRef,
        (row, target): (RowId, Option<HitTarget>),
        cx: &mut Context<'_, Self>,
    ) {
        if !self.enter_space(space, cx) {
            return;
        }
        match target {
            Some(HitTarget::Opens) => {
                self.reveal_row(&row, cx);
                self.send(Command::OpenRow(row), cx);
            },
            Some(HitTarget::Unfolds(rows)) => {
                self.tree.unfold(&rows);
                self.changed(cx);
            },
            None => {},
        }
    }

    pub(crate) fn owner_action_in(
        &mut self,
        (project, item): (ProjectId, SpaceAction),
        cx: &mut Context<'_, Self>,
    ) {
        let command = Command::OwnerAction {
            space: project.clone(),
            folder: None,
            extension: item.action.extension.clone(),
            action: item.action.id.clone(),
            values: Box::new(OwnerValues::asked_by(&item)),
        };
        self.run_in_space((project, command), cx);
    }

    pub(crate) fn new_folder_in(
        &mut self,
        project: ProjectId,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.run_in_space((project, Command::CreateFolder(None)), cx);
    }

    fn run_in_space(
        &mut self,
        (project, command): (ProjectId, Command),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(space) = self.viewed_space(&project) else {
            return;
        };
        if self.enter_space((space.host, project), cx) {
            self.send(command, cx);
        }
    }

    fn shows_space(
        &self,
        (host, project): &SpaceRef,
    ) -> bool {
        let shown = self.data.shown_host();
        shown.as_ref() == Some(host) && self.data.active_project().as_ref() == Some(project)
    }

    fn enter_space(
        &mut self,
        (host, project): SpaceRef,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        self.close_overview(cx);
        let elsewhere = self.data.shown_host().as_ref() != Some(&host);
        if elsewhere && !self.send_checked(Command::SelectHost(host), cx) {
            return false;
        }
        self.space = None;
        self.slide.snap_to(project.clone());
        self.send_checked(Command::SelectProject(project), cx)
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Expansion, HitTarget, HostId, Nesting, OwnerValues, Row, RowKind};

    use crate::test_support::context_press;
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    fn still(cx: &mut gpui::VisualTestContext) {
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
    }

    #[gpui::test]
    fn a_picked_hit_unfolds_the_rows_above_what_it_opens(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        still(cx);
        let mut group = Row::new("group", RowKind::Folder, 0, "group");
        group.nesting = Nesting::Parent;
        group.starts = Expansion::Collapsed;
        recorder.fill(
            "inv",
            vec![group.clone(), Row::new("within", RowKind::Chat, 1, "Fix")],
        );
        let space = (HostId::from("local"), ProjectId::from("inv"));
        sidebar.update(cx, |this, cx| {
            this.listed.clear();
            let hit = (RowId::from("within"), Some(HitTarget::Opens));
            this.pick_row(space, hit, cx);
        });
        cx.run_until_parked();
        assert!(!sidebar.read_with(cx, |this, _| this.tree.is_folded(&group)));
        let opened = Command::OpenRow(RowId::from("within"));
        assert!(recorder.sent().contains(&opened));
    }

    #[gpui::test]
    fn the_menu_acts_on_its_row_s_space(cx: &mut TestAppContext) {
        let selected = || Command::SelectProject(ProjectId::from("website"));
        let import = Command::OwnerAction {
            space: ProjectId::from("website"),
            folder: None,
            extension: "git".into(),
            action: "git.add-repo".into(),
            values: Box::new(OwnerValues::Directory {
                title: "Add repository".into(),
                submit: "Add repository".into(),
            }),
        };
        let cases = [
            (2, vec![selected(), import]),
            (3, vec![selected(), Command::CreateFolder(None)]),
        ];
        for (entry, wanted) in cases {
            answer_menus_with(cx, Some(vec![entry]));
            let (recorder, _, cx) = open(&mut *cx, DemoShell::rich().with_git_space_actions());
            still(cx);
            press(cx, "space-button");
            context_press(cx, "space-row-website");
            assert_eq!(recorder.sent(), wanted, "entry {entry}");
            let open = cx.debug_bounds("space-search").is_some();
            assert!(!open, "entry {entry}: closed");
        }
    }
}
