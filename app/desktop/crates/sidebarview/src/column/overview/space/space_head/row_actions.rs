use gpui::{Context, Pixels, Point, Window};
use sidebar::{MenuEntry, ProjectId, space_menu};
use ui::PopoverHandle;

use crate::sidebar::Sidebar;

impl Sidebar {
    pub(crate) fn rename_space(
        &mut self,
        project: ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(space) = self.viewed_space(&project) else {
            return;
        };
        self.open_overview(window, cx);
        self.start_project_rename((project, &space.name), window, cx);
    }

    pub(crate) fn change_space_icon(
        &mut self,
        project: ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.open_overview(window, cx);
        let Some(overview) = self.overview.as_mut() else {
            return;
        };
        let handle = PopoverHandle::new(cx);
        handle.open(window, cx);
        overview.icon = Some((project, handle));
    }

    pub(crate) fn open_space_menu(
        &mut self,
        (project, at): (&ProjectId, Point<Pixels>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let entries = self.space_entries(project);
        if let Some(overview) = self.overview.as_mut() {
            overview.menu = Some(project.clone());
        }
        Self::pop_menu((entries, at), window, cx);
        cx.notify();
    }

    pub(crate) fn space_entries(
        &self,
        project: &ProjectId,
    ) -> Vec<MenuEntry> {
        space_menu(self.data.as_ref(), project)
    }

    pub(crate) fn release_space_menu(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(overview) = self.overview.as_mut() {
            overview.menu = None;
            cx.notify();
        }
    }
}

#[cfg(test)]
mod tests {
    use sidebar::SpaceIcon;
    use slotview::SpaceAction;

    use crate::test_support::prelude::*;
    use crate::test_support::{context_press, press};

    fn still(cx: &mut gpui::VisualTestContext) {
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
    }

    #[gpui::test]
    fn the_three_dots_open_the_same_menu_without_picking_the_space(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        still(cx);
        press(cx, "space-button");
        press(cx, "space-dots-website");
        assert_eq!(popped.borrow().len(), 1);
        let marked = sidebar.read_with(cx, |this, _| {
            this.overview.as_ref().map(|view| view.menu.clone())
        });
        assert_eq!(marked, Some(None), "released once the menu closed");
        assert_eq!(recorder.sent(), vec![]);
        assert!(cx.debug_bounds("space-search").is_some(), "still open");
    }

    #[gpui::test]
    fn renaming_from_the_menu_edits_the_name_in_the_row(cx: &mut TestAppContext) {
        let renamed = Command::RenameProject {
            project: ProjectId::from("website"),
            name: "Atlas".into(),
        };
        let cases = [("Atlas", vec![renamed]), ("", vec![])];
        for (typed, wanted) in cases {
            answer_menus_with(cx, Some(vec![0]));
            let (recorder, sidebar, cx) = open(&mut *cx, DemoShell::rich());
            still(cx);
            press(cx, "space-button");
            context_press(cx, "space-row-website");
            cx.simulate_input(typed);
            press(cx, "space-rename");
            cx.simulate_keystrokes("enter");
            cx.run_until_parked();
            assert_eq!(recorder.sent(), wanted, "{typed:?}");
            assert!(sidebar.read_with(cx, |this, _| this.inline.is_none()));
            assert!(cx.debug_bounds("space-search").is_some(), "{typed:?}: open");
        }
    }

    #[gpui::test]
    fn change_icon_opens_the_editor_on_that_row(cx: &mut TestAppContext) {
        answer_menus_with(cx, Some(vec![1]));
        let (_, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        press(cx, "space-button");
        assert!(cx.debug_bounds("icon-editor").is_none(), "closed at first");
        context_press(cx, "space-row-website");
        let editor = cx.debug_bounds("icon-editor").expect("the editor");
        let row = cx.debug_bounds("space-row-website").expect("the row");
        assert!(editor.top() >= row.bottom(), "{editor:?} under {row:?}");
    }

    #[gpui::test]
    fn escape_closes_the_icon_editor_and_gives_the_keyboard_back(cx: &mut TestAppContext) {
        answer_menus_with(cx, Some(vec![1]));
        let (_, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        cx.update(|window, _| window.activate_window());
        press(cx, "space-button");
        let before = cx.update(|window, cx| window.focused(cx));
        context_press(cx, "space-row-website");
        escape_leaves_the_view(cx, before.as_ref());
        context_press(cx, "space-row-website");
        let actions = cx.debug_bounds("icon-actions").expect("opened");
        let emoji = point(actions.right() - px(4.0), actions.center().y);
        cx.simulate_click(emoji, gpui::Modifiers::none());
        cx.run_until_parked();
        escape_leaves_the_view(cx, before.as_ref());
    }

    fn escape_leaves_the_view(
        cx: &mut gpui::VisualTestContext,
        before: Option<&gpui::FocusHandle>,
    ) {
        assert!(cx.debug_bounds("icon-editor").is_some(), "opened");
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert!(cx.debug_bounds("icon-editor").is_none(), "closed");
        assert!(cx.debug_bounds("space-search").is_some(), "view open");
        let after = cx.update(|window, cx| window.focused(cx));
        assert_eq!(after.as_ref(), before, "back in the search field");
    }

    #[gpui::test]
    fn delete_space_asks_before_removing(cx: &mut TestAppContext) {
        answer_menus_with(cx, Some(vec![5]));
        let asked = crate::test_support::answer_alerts_with(cx, None);
        let (recorder, _, cx) = open(cx, DemoShell::rich().with_git_space_actions());
        still(cx);
        press(cx, "space-button");
        context_press(cx, "space-row-website");
        assert_eq!(asked.borrow().len(), 1, "asked once");
        assert_eq!(recorder.sent(), vec![], "nothing before the answer");
    }

    const GIT: &str = "git";
    const RELABELED: &str = "Prune all";
    const STATED_LIST: &str =
        r#"[{"id":"git.prune","placement":"menu","on":"stated","label":"Prune"}]"#;

    fn declared(json: &str) -> Vec<SpaceAction> {
        SpaceAction::read_all(json)
            .unwrap_or_default()
            .into_iter()
            .map(|item| item.of_extension(GIT, "Git"))
            .collect()
    }

    #[gpui::test]
    fn a_stated_item_shows_once_its_own_extension_pushes_it(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let shell = DemoShell::reference().with_space_actions(declared(STATED_LIST));
        let (recorder, sidebar, cx) = open(cx, shell);
        recorder.push_state(GIT, r#"[{"id":"git.prune","label":"Prune all"}]"#);
        sidebar.update_in(cx, |this, window, cx| {
            let project = sidebar::ActiveSpace::active_project(this.data.as_ref());
            let project = project.expect("a shown space");
            this.open_space_menu((&project, gpui::Point::default()), window, cx);
        });
        let labels: Vec<_> = popped
            .borrow()
            .iter()
            .map(|request| menu_labels(&request.entries))
            .collect();
        assert!(labels[0].contains(&RELABELED.into()), "{labels:?}");
    }

    #[gpui::test]
    fn a_space_whose_host_takes_no_icon_is_not_offered_one(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let unserved = Command::SetSpaceIcon {
            project: ProjectId::from("inv"),
            icon: SpaceIcon::Default,
        };
        let shell = DemoShell::reference()
            .with_git_space_actions()
            .refusing(unserved);
        let (_, sidebar, cx) = open(cx, shell);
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
