use gpui::{
    Div, FontWeight, Hsla, InteractiveElement, IntoElement, MouseButton, ParentElement, Styled,
    div, px,
};
use sidebar::{Editing, Project, ProjectId};
use ui::{Palette, Pose};

use crate::panels::{RowInput, Trailing, input_view};
use crate::sidebar::Sidebar;

const NAME_SIZE: f32 = 13.0;
const SUB_SIZE: f32 = 10.5;
const SUB_LINE: f32 = 13.0;
const SELECTED_SUB_ALPHA: f32 = 0.65;

impl Sidebar {
    pub(super) fn space_name(
        &self,
        (project, current): (&Project, Pose),
        repositories: String,
        face: (&'static str, &Palette),
    ) -> Div {
        if let Some(input) = self.renaming_input(&project.id) {
            return column().child(rename_field(&input, face));
        }
        let (mono, palette) = face;
        let sub = sub_ink(palette, current);
        two_lines((project.name.clone(), repositories), (mono, sub))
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

fn sub_ink(
    palette: &Palette,
    current: Pose,
) -> Hsla {
    match current {
        Pose::Off => palette.muted_foreground(),
        Pose::On => palette
            .sidebar_selected_foreground()
            .opacity(SELECTED_SUB_ALPHA),
    }
}

pub(super) fn two_lines(
    (name, sub): (String, String),
    (mono, ink): (&'static str, Hsla),
) -> Div {
    let name = div()
        .truncate()
        .text_size(px(NAME_SIZE))
        .font_weight(FontWeight::MEDIUM)
        .child(name);
    let sub = (!sub.is_empty()).then(|| sub_line(sub, (mono, ink)));
    column().child(name).children(sub)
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

fn sub_line(
    text: String,
    (mono, ink): (&'static str, Hsla),
) -> Div {
    div()
        .truncate()
        .font_family(mono)
        .text_size(px(SUB_SIZE))
        .line_height(px(SUB_LINE))
        .font_weight(FontWeight::NORMAL)
        .text_color(ink)
        .child(text)
}

#[cfg(test)]
mod tests {
    use sidebar::{Command, ProjectId};
    use ui::{SpaceTint, Surface, Theme};

    use super::*;
    use crate::test_support::prelude::*;

    #[test]
    fn the_second_line_is_muted_ink_on_the_gradient_and_dark_on_the_selected_pill() {
        let tint =
            SpaceTint::of(gpui::rgb(0x0033_6699), ui::Appearance::Dark).with_muted_alpha(0.8);
        let theme = Theme::default()
            .with_mode(ui::ThemeMode::Light)
            .with_tint(tint);
        let palette = theme.palette(Surface::Chrome);
        assert_eq!(sub_ink(&palette, Pose::Off), palette.muted_foreground());
        let selected = palette.sidebar_selected_foreground();
        assert_eq!(sub_ink(&palette, Pose::On), selected.opacity(0.65));
    }

    #[gpui::test]
    fn a_refused_name_stays_in_the_row_under_its_reason(cx: &mut TestAppContext) {
        let taken = Command::RenameProject {
            project: ProjectId::from("inv"),
            name: "api".into(),
        };
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.refuse(taken, "\"api\" already exists");
        sidebar.update_in(cx, |this, window, cx| {
            this.toggle_space_list(window, cx);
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
