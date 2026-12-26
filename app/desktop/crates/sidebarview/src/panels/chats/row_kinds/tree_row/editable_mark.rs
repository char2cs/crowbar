use std::rc::Rc;

use gpui::{
    AnyElement, App, Context, ElementId, Entity, InteractiveElement as _, IntoElement, MouseButton,
    ParentElement, SharedString, Styled, WeakEntity, Window, div, px,
};
use sidebar::{
    AvatarTint, Command, FolderIcon, IconChoice, IconTarget, Mark, OwnerValues, ProjectId, Row,
    RowId, SpaceIcon,
};
use ui::{Placement, Popover, Tooltip};

use crate::column::space::space_icon::edit_pencil::{GROUP, edit_pencil};
use crate::column::{IconEditor, SPACE_TILE};
use crate::sidebar::Sidebar;

fn shown_icon(mark: Option<&Mark>) -> SpaceIcon {
    match mark {
        Some(Mark::Emoji(text)) => SpaceIcon::Emoji(text.clone()),
        Some(Mark::Image(path)) => SpaceIcon::Image(path.to_string_lossy().into_owned()),
        _ => SpaceIcon::Default,
    }
}

fn letter_of(row: &Row) -> Mark {
    if let Some(Mark::Letter { letter, tint }) = row.mark {
        return Mark::Letter { letter, tint };
    }
    let letter = row
        .label
        .chars()
        .next()
        .map_or('R', |c| c.to_ascii_uppercase());
    Mark::Letter {
        letter,
        tint: AvatarTint::default(),
    }
}

#[derive(Clone)]
struct EditableMark {
    sidebar: WeakEntity<Sidebar>,
    row: RowId,
    owner: String,
}

impl EditableMark {
    fn icon(
        &self,
        cx: &App,
    ) -> Option<(ProjectId, FolderIcon)> {
        let this = self.sidebar.upgrade()?.read(cx);
        let project = this.data.active_project()?;
        let icon = this.data.folder_icon(&project, &self.owner)?;
        Some((project, icon))
    }

    fn busy(
        &self,
        cx: &App,
    ) -> bool {
        let target = IconTarget::Repo(self.row.clone());
        self.sidebar
            .upgrade()
            .is_some_and(|this| this.read(cx).data.icon_busy(&target))
    }

    fn choose(
        &self,
        choice: IconChoice,
        cx: &mut App,
    ) {
        let Some((space, icon)) = self.icon(cx) else {
            return;
        };
        let command = Command::OwnerAction {
            space,
            folder: Some(self.row.clone()),
            extension: icon.extension,
            action: icon.action,
            values: Box::new(OwnerValues::Icon(choice)),
        };
        self.sidebar
            .update(cx, |this, cx| this.send(command, cx))
            .unwrap_or_else(|error| {
                tracing::debug!(%error, "sidebar closed before the folder icon");
            });
    }

    fn editor(
        &self,
        cx: &mut Context<'_, IconEditor>,
    ) -> IconEditor {
        let (reader, picker) = (self.clone(), self.clone());
        let busy = Rc::new(move |cx: &App| reader.busy(cx));
        let pick = Rc::new(move |icon: SpaceIcon, cx: &mut App| {
            picker.choose(IconChoice::Set(icon), cx);
        });
        IconEditor::new((pick, busy), cx)
    }

    fn open(
        &self,
        shown: (SpaceIcon, Mark),
        (window, cx): (&mut Window, &mut App),
    ) -> Entity<IconEditor> {
        let key = SharedString::from(format!("repo-icon-editor-{}", self.row.as_str()));
        let built = self.clone();
        let editor =
            window.use_keyed_state(ElementId::from(key), cx, move |_, cx| built.editor(cx));
        let sources = self.icon(cx).map(|(_, icon)| icon.sources);
        let chooser = self.clone();
        let source = Rc::new(move |source: &str, cx: &mut App| {
            chooser.choose(IconChoice::Source(source.to_owned()), cx);
        });
        editor.update(cx, |editor, _| {
            editor.show(shown);
            editor.offer(sources.unwrap_or_default(), source);
        });
        editor
    }
}

pub(crate) fn editable_mark(
    row: &Row,
    owner: String,
    mark: AnyElement,
    sidebar: WeakEntity<Sidebar>,
) -> AnyElement {
    let key = SharedString::from(format!("repo-icon-{}", row.id.as_str()));
    let shown = (shown_icon(row.mark.as_ref()), letter_of(row));
    let editable = EditableMark {
        sidebar,
        row: row.id.clone(),
        owner,
    };
    let marked = div()
        .relative()
        .size(px(SPACE_TILE))
        .group(GROUP)
        .debug_selector(|| "repo-mark".into())
        .child(mark)
        .child(edit_pencil(px(SPACE_TILE)));
    let popover = Popover::new(ElementId::from(key), marked, move |window, cx| {
        editable.open(shown.clone(), (window, cx))
    })
    .placement(Placement::Right);
    hinted(row, popover)
}

fn hinted(
    row: &Row,
    popover: Popover,
) -> AnyElement {
    let tip = SharedString::from(format!("repo-icon-tip-{}", row.id.as_str()));
    div()
        .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
        .child(Tooltip::new(tip, "Change icon", popover))
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;

    use gpui::{Modifiers, TestAppContext};

    use super::*;
    use crate::test_support::hover;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn pressing_a_repo_mark_opens_its_popover_without_folding_and_an_emoji_sets_the_repo_icon(
        cx: &mut TestAppContext
    ) {
        let mut floating =
            crate::test_support::open_floating(cx, DemoShell::reference().with_git_owned_folder());
        let mark = floating.window.debug_bounds("repo-mark");
        assert!(
            mark.is_some(),
            "the repo header's mark is the popover's trigger"
        );
        let mark = mark.unwrap_or_default();
        floating
            .window
            .simulate_click(mark.center(), Modifiers::none());
        floating.window.run_until_parked();
        assert!(floating.window.debug_bounds("icon-editor").is_some());
        let folded = floating
            .sidebar
            .read_with(&floating.window, |this, _| this.tree.folded().count());
        assert_eq!(folded, 0, "the press does not fold the repo");
        let actions = floating
            .window
            .debug_bounds("icon-actions")
            .unwrap_or_default();
        floating
            .window
            .simulate_click(actions.center(), Modifiers::none());
        floating.window.simulate_input("⭐");
        floating.window.simulate_keystrokes("enter");
        floating.window.run_until_parked();
        let want = owner_action(IconChoice::Set(SpaceIcon::Emoji("⭐".into())));
        assert_eq!(floating.recorder.sent(), vec![want]);
    }

    fn owner_action(choice: IconChoice) -> Command {
        Command::OwnerAction {
            space: ProjectId::from("inv"),
            folder: Some(RowId::from("demo")),
            extension: "git".into(),
            action: "git.change-icon".into(),
            values: Box::new(OwnerValues::Icon(choice)),
        }
    }

    #[gpui::test]
    fn an_owners_declared_source_button_sends_its_id_to_the_owners_icon_action(
        cx: &mut TestAppContext
    ) {
        let data = DemoShell::reference().with_git_owned_folder();
        let mut floating = crate::test_support::open_floating(cx, data);
        let mark = floating
            .window
            .debug_bounds("repo-mark")
            .unwrap_or_default();
        floating
            .window
            .simulate_click(mark.center(), Modifiers::none());
        floating.window.run_until_parked();
        let actions = floating
            .window
            .debug_bounds("icon-actions")
            .unwrap_or_default();
        let source = point(actions.right() - px(4.0), actions.center().y);
        floating.window.simulate_click(source, Modifiers::none());
        floating.window.run_until_parked();
        let want = owner_action(IconChoice::Source("forge".into()));
        assert_eq!(floating.recorder.sent(), vec![want]);
    }

    #[gpui::test]
    fn a_row_whose_owner_declares_no_icon_action_has_no_editable_mark(cx: &mut TestAppContext) {
        let mut floating = crate::test_support::open_floating(cx, DemoShell::reference());
        assert!(floating.window.debug_bounds("repo-mark").is_none());
    }

    #[gpui::test]
    fn a_repo_popover_takes_no_press_while_a_request_for_its_icon_runs(cx: &mut TestAppContext) {
        let busy = IconTarget::Repo(RowId::from("demo"));
        let data = DemoShell::reference()
            .with_git_owned_folder()
            .with_busy_icon(busy);
        let mut floating = crate::test_support::open_floating(cx, data);
        let mark = floating
            .window
            .debug_bounds("repo-mark")
            .unwrap_or_default();
        floating
            .window
            .simulate_click(mark.center(), Modifiers::none());
        floating.window.run_until_parked();
        let actions = floating
            .window
            .debug_bounds("icon-actions")
            .unwrap_or_default();
        let github = point(actions.right() - px(4.0), actions.center().y);
        for press in [actions.center(), github] {
            floating.window.simulate_click(press, Modifiers::none());
        }
        floating.window.simulate_input("⭐");
        floating.window.simulate_keystrokes("enter");
        floating.window.run_until_parked();
        assert_eq!(
            floating.recorder.sent(),
            Vec::new(),
            "Emoji and the owner's source buttons are disabled, as develop's while loading"
        );
    }

    #[test]
    fn the_popover_previews_the_rows_icon_over_its_letter_tile() {
        let mut row = Row::new("r", sidebar::RowKind::Folder, 0, "checkout");
        row.mark = Some(Mark::Emoji("⭐".into()));
        assert_eq!(shown_icon(row.mark.as_ref()), SpaceIcon::Emoji("⭐".into()));
        assert_eq!(
            letter_of(&row),
            Mark::Letter {
                letter: 'C',
                tint: AvatarTint::default()
            }
        );
        row.mark = Some(Mark::Image(PathBuf::from("/i.png")));
        assert_eq!(
            shown_icon(row.mark.as_ref()),
            SpaceIcon::Image("/i.png".into())
        );
    }

    #[gpui::test]
    fn the_repo_mark_says_what_a_press_does(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::reference().with_git_owned_folder());
        hover(cx, "repo-mark");
        let tooltip = "tooltip-repo-icon-tip-demo";
        assert!(cx.debug_bounds(tooltip).is_some());
    }
}
