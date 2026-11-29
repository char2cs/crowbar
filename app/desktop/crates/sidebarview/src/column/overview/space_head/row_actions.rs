use gpui::{Context, Pixels, Point, Window};
use sidebar::{Command, ProjectId, SpaceIcon};
use ui::PopoverHandle;

use crate::column::overview::space_head::space_menu::{changes_icon, space_menu};
use crate::sidebar::Sidebar;

impl Sidebar {
    pub(crate) fn rename_space(
        &mut self,
        project: ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let mut spaces = self.data.projects().into_iter();
        let Some(space) = spaces.find(|space| space.id == project) else {
            return;
        };
        self.start_project_rename((project, &space.name), window, cx);
    }

    pub(crate) fn change_space_icon(
        &mut self,
        project: ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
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
        let offers_icon = self.data.serves(&Command::SetSpaceIcon {
            project: project.clone(),
            icon: SpaceIcon::Default,
        });
        let entries = space_menu(project)
            .into_iter()
            .filter(|entry| offers_icon || !changes_icon(entry))
            .collect();
        if let Some(overview) = self.overview.as_mut() {
            overview.menu = Some(project.clone());
        }
        Self::pop_menu((entries, at), window, cx);
        cx.notify();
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
    fn delete_space_asks_before_removing(cx: &mut TestAppContext) {
        answer_menus_with(cx, Some(vec![5]));
        let asked = crate::test_support::answer_alerts_with(cx, None);
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        press(cx, "space-button");
        context_press(cx, "space-row-website");
        assert_eq!(asked.borrow().len(), 1, "asked once");
        assert_eq!(recorder.sent(), vec![], "nothing before the answer");
    }
}
