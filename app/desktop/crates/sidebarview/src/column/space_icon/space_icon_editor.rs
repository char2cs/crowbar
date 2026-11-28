use std::rc::Rc;

use gpui::{App, Context, ElementId, Entity, SharedString, WeakEntity, Window};
use sidebar::{Command, IconTarget, ProjectId, SpaceIcon};

use crate::column::IconEditor;
use crate::sidebar::Sidebar;

fn space_editor(
    sidebar: WeakEntity<Sidebar>,
    project: ProjectId,
    cx: &mut Context<'_, IconEditor>,
) -> IconEditor {
    let reader = sidebar.clone();
    let target = IconTarget::Space(project.clone());
    let busy = Rc::new(move |cx: &App| {
        reader
            .upgrade()
            .is_some_and(|this| this.read(cx).data.icon_busy(&target))
    });
    let pick = Rc::new(move |icon: SpaceIcon, cx: &mut App| {
        let project = project.clone();
        let command = Command::SetSpaceIcon { project, icon };
        sidebar
            .update(cx, |this, cx| this.send(command, cx))
            .unwrap_or_else(|error| tracing::debug!(%error, "sidebar closed before the icon"));
    });
    IconEditor::new((pick, busy), cx)
}

pub(crate) fn space_icon_editor(
    (window, cx): (&mut Window, &mut App),
    (sidebar, project): (&WeakEntity<Sidebar>, &ProjectId),
) -> Entity<IconEditor> {
    let key = SharedString::from(format!("space-icon-editor-{}", project.as_str()));
    let (sidebar, project) = (sidebar.clone(), project.clone());
    window.use_keyed_state(ElementId::from(key), cx, move |_, cx| {
        space_editor(sidebar, project, cx)
    })
}

#[cfg(test)]
mod tests {
    use gpui::Modifiers;
    use sidebar::SpaceIcon;

    use crate::test_support::prelude::*;

    #[gpui::test]
    fn an_icon_picked_in_a_row_s_editor_is_set_on_that_space(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update_in(cx, |this, window, cx| {
            this.toggle_space_list(window, cx);
            this.apply(Intent::ChangeSpaceIcon(ProjectId::from("api")), window, cx);
        });
        cx.run_until_parked();
        let actions = cx.debug_bounds("icon-actions").expect("the actions");
        let emoji = point(actions.right() - px(4.0), actions.center().y);
        cx.simulate_click(emoji, Modifiers::none());
        cx.run_until_parked();
        cx.simulate_input("🚀");
        cx.simulate_keystrokes("enter");
        cx.run_until_parked();
        let want = Command::SetSpaceIcon {
            project: ProjectId::from("api"),
            icon: SpaceIcon::Emoji("🚀".into()),
        };
        assert_eq!(recorder.sent(), vec![want]);
    }
}
