use gpui::{
    Div, FontWeight, InteractiveElement, IntoElement, MouseButton, ParentElement, Styled, div,
};
use sidebar::{Editing, Project, ProjectId};
use ui::Palette;
use ui::text_size;

use crate::panels::{RowInput, Trailing, input_view};
use crate::sidebar::Sidebar;

const NAME_SIZE: f32 = 13.0;

impl Sidebar {
    pub(super) fn space_name(
        &self,
        project: &Project,
        face: (&'static str, &Palette),
    ) -> Div {
        if let Some(input) = self.renaming_input(&project.id) {
            return column().child(rename_field(&input, face));
        }
        let name = div()
            .truncate()
            .text_size(text_size::of(NAME_SIZE))
            .font_weight(FontWeight::SEMIBOLD)
            .child(project.name.clone());
        column().child(name)
    }

    fn renaming_input(
        &self,
        project: &ProjectId,
    ) -> Option<RowInput> {
        let renaming = Editing::RenamingProject(project.clone());
        let edit = self
            .inline
            .as_ref()
            .filter(|_| self.tree.editing() == &renaming)?;
        Some(RowInput {
            field: edit.input.clone(),
            error: edit.error.clone(),
            trailing: Trailing::Hidden,
        })
    }
}

fn column() -> Div {
    div().flex().flex_col().flex_1().min_w_0().overflow_hidden()
}

fn rename_field(
    input: &RowInput,
    face: (&'static str, &Palette),
) -> impl IntoElement {
    div()
        .debug_selector(|| "space-rename".into())
        .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
        .child(input_view(input, face))
}

#[cfg(test)]
mod tests {
    use sidebar::{Command, ProjectId};

    use crate::test_support::prelude::*;

    #[gpui::test]
    fn a_refused_name_stays_in_the_row_under_its_reason(cx: &mut TestAppContext) {
        let taken = Command::RenameProject {
            project: ProjectId::from("inv"),
            name: "api".into(),
        };
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.refuse(taken, "\"api\" already exists");
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        sidebar.update_in(cx, |this, window, cx| {
            this.open_overview(window, cx);
            this.apply(Intent::RenameSpace(ProjectId::from("inv")), window, cx);
        });
        cx.run_until_parked();
        cx.simulate_input("api");
        cx.simulate_keystrokes("enter");
        cx.run_until_parked();
        let error = sidebar.read_with(cx, |this, _| {
            this.inline.as_ref().and_then(|edit| edit.error.clone())
        });
        assert_eq!(error.as_deref(), Some("\"api\" already exists"));
        assert!(cx.debug_bounds("space-rename").is_some());
    }
}
