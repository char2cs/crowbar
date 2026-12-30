use gpui::{Context, Pixels, Point, Window};
use sidebar::{MenuContext, ProjectTree, Row, RowId, row_menu};

use crate::sidebar::Sidebar;

impl Sidebar {
    pub(super) fn open_row_menu(
        &mut self,
        (id, at): (&RowId, Point<Pixels>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((_, row)) = self.listed_row_anywhere(id) else {
            return;
        };
        let entries = row_menu(&row, &MenuContext::of(self.data.as_ref(), id));
        Self::pop_menu((entries, at), window, cx);
    }

    pub(super) fn listed_row_anywhere(
        &mut self,
        id: &RowId,
    ) -> Option<(ProjectTree, Row)> {
        let spaces = self.listed();
        spaces.iter().find_map(|(_, tree)| {
            let row = tree.rows.iter().find(|row| &row.id == id)?;
            Some((tree.clone(), row.clone()))
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px};
    use sidebar::{Intent, MenuEntry, RowKind};
    use slotview::{Action, ActionState};
    use ui::AlertRequest;

    use super::*;
    use crate::sidebar::row::RowAction;
    use crate::test_support::prelude::*;

    const CASES: [(&str, &[f32]); 2] = [("chat", &[40.0]), ("gone", &[])];

    fn asked_at(
        cx: &mut TestAppContext,
        row: &str,
    ) -> Vec<Point<Pixels>> {
        let popped = answer_menus_with(cx, None);
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let action = RowAction::Menu {
            row: RowId::from(row),
            at: point(px(40.0), px(200.0)),
        };
        sidebar.update_in(cx, |this, window, cx| this.act(action, window, cx));
        let asked = popped.borrow();
        asked.iter().map(|request| request.at).collect()
    }

    #[gpui::test]
    fn a_row_menu_opens_at_the_pointer_only_for_a_listed_row(cx: &mut TestAppContext) {
        for (row, opened) in CASES {
            let wanted: Vec<_> = opened.iter().map(|x| point(px(*x), px(200.0))).collect();
            assert_eq!(asked_at(&mut *cx, row), wanted, "{row}");
        }
    }

    fn is_held(
        sidebar: &Sidebar,
        row: &RowId,
    ) -> bool {
        sidebar.tree.removals().tray().get(row).is_some()
    }

    #[gpui::test]
    fn a_row_of_another_space_answers_its_menu_and_can_be_removed(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.fill("website", vec![Row::new("far", RowKind::Chat, 0, "Far")]);
        let far = RowId::from("far");
        let menu = RowAction::Menu {
            row: far.clone(),
            at: point(px(0.0), px(0.0)),
        };
        sidebar.update_in(cx, |this, window, cx| {
            this.data_changed(cx);
            this.act(menu, window, cx);
            this.apply(Intent::RequestRemoval(far.clone()), window, cx);
        });
        assert!(!popped.borrow().is_empty(), "its menu");
        let held = sidebar.read_with(cx, |this, _| is_held(this, &far));
        assert!(held, "held for removal");
    }

    type ItemCase = (&'static str, &'static str, &'static str, usize);

    const ITEM_CASES: &[ItemCase] = &[
        (
            "git.lock",
            "Lock",
            r#"{"id":"git.lock","placement":"menu","on":"stated","label":"Lock"}"#,
            0,
        ),
        (
            "git.import-branches",
            "Import branches",
            concat!(
                r#"{"id":"git.import-branches","placement":"menu","on":"stated","#,
                r#""label":"Import branches","opens":{"newThread":{"mode":"import"}}}"#,
            ),
            0,
        ),
        (
            "git.remove",
            "Delete Repo",
            concat!(
                r#"{"id":"git.remove","placement":"menu","on":"stated","label":"Delete Repo","#,
                r#""hold":true,"opens":{"modal":"remove-repo","onClose":"git.remove-done"}}"#,
            ),
            0,
        ),
        (
            "git.prune",
            "Prune",
            concat!(
                r#"{"id":"git.prune","placement":"menu","on":"stated","label":"Prune","#,
                r#""confirm":{"title":"Prune?","confirmLabel":"Prune","destructive":true}}"#,
            ),
            1,
        ),
    ];

    fn pushed(
        id: &str,
        declared: &str,
    ) -> Row {
        let declared = Action::read_all(&format!("[{declared}]")).unwrap_or_default();
        let states = ActionState::read_all(&format!(r#"[{{"id":"{id}"}}]"#)).unwrap_or_default();
        let mut row = Row::new("r", RowKind::Folder, 0, "demo");
        let resolved = Action::resolve_all(&declared, &states, None).into_iter();
        row.actions = resolved
            .map(|action| action.of_extension("git", "Git"))
            .collect();
        row
    }

    fn chosen(
        row: &Row,
        label: &str,
    ) -> Intent {
        let listed =
            row_menu(row, &MenuContext::default())
                .into_iter()
                .find_map(|entry| match entry {
                    MenuEntry::Action {
                        label: found,
                        intent,
                        ..
                    } => (found == label).then_some(intent),
                    _ => None,
                });
        let Some(intent) = listed else {
            panic!("{label} is listed");
        };
        intent
    }

    fn run_of(action: &str) -> Command {
        Command::RunRowAction {
            row: RowId::from("r"),
            extension: "git".into(),
            action: action.to_owned(),
        }
    }

    #[gpui::test]
    fn a_chosen_extension_item_runs_on_its_row_like_a_hover_button(cx: &mut TestAppContext) {
        let asked = crate::test_support::answer_alerts_with(cx, Some(AlertRequest::GO));
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        for (action, label, declared, confirms) in ITEM_CASES {
            let intent = chosen(&pushed(action, declared), label);
            let (asked_before, sent_before) = (asked.borrow().len(), recorder.sent().len());
            sidebar.update_in(cx, |this, window, cx| this.apply(intent, window, cx));
            cx.run_until_parked();
            let wanted = run_of(action);
            assert_eq!(&recorder.sent()[sent_before..], [wanted], "{action}");
            assert_eq!(asked.borrow().len() - asked_before, *confirms, "{action}");
        }
    }
}
