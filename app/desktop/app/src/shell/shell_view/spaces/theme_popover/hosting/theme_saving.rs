use gpui::Context;
use gradient::SpaceTheme;
use themepicker::PickerEvent;

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::sidebar::file_tree_flag::refusal;
use crate::shell::window::notice_key::NoticeKey;

impl ShellView {
    pub(super) fn on_edited_theme(
        &mut self,
        event: &PickerEvent,
        cx: &mut Context<'_, Self>,
    ) {
        let space = self.theme_popover.as_ref().map(|open| open.space.clone());
        match (event, space) {
            (PickerEvent::Previewed(_), Some(_)) => self.apply_space_theme(cx),
            (PickerEvent::Changed(theme), Some(space)) => self.keep_theme(&space, theme, cx),
            _ => {},
        }
    }

    pub(super) fn keep_theme(
        &mut self,
        space: &str,
        theme: &SpaceTheme,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(settings) = self.settings_backend() else {
            return;
        };
        if let Err(error) = store::save_space_theme(&settings, space, theme) {
            self.show_notice(NoticeKey::Command, refusal(&error), cx);
        }
        self.apply_space_theme(cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Hsla, Modifiers, MouseButton, Pixels, Point, TestAppContext};
    use gradient::SpaceTheme;
    use ui::{Surface, Theme};

    use super::super::tests::{Rig, spaces};
    use crate::shell::shell_view::ShellView;

    impl Rig {
        fn let_go(
            &mut self,
            at: Point<Pixels>,
        ) {
            self.opened
                .window
                .simulate_mouse_up(at, MouseButton::Left, Modifiers::none());
            self.opened.window.run_until_parked();
        }

        fn theme_pushes(&self) -> usize {
            let calls = self.opened.mock.calls();
            let themed = |call: &&webview::Call| matches!(call, webview::Call::Eval { script, .. } if script.contains("sidebar-count-added"));
            calls.iter().filter(themed).count()
        }

        fn primary(&mut self) -> Hsla {
            self.opened
                .window
                .update(|window, cx| Theme::of(window, cx).palette(Surface::Window).primary())
        }
    }

    #[gpui::test]
    fn an_edit_is_saved_to_the_space_and_repaints_it(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        let before = rig.primary();
        rig.edit_theme();
        rig.place_a_dot();
        assert_eq!(rig.saved("a").field().dots().len(), 1, "saved");
        assert_eq!(rig.saved("b"), SpaceTheme::default(), "only this space");
        assert_ne!(rig.primary(), before, "repainted");
    }

    #[gpui::test]
    fn a_drag_previews_and_saves_only_when_released(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        crate::shell::shell_view::tests::register_chat(&mut rig.opened);
        rig.edit_theme();
        rig.place_a_dot();
        let (placed, accent) = (rig.saved("a"), rig.primary());
        let sent = rig.theme_pushes();
        let (from, to) = (
            rig.bounds("theme-primary").center(),
            rig.in_field(60.0, 171.0),
        );
        rig.drag(from, to);
        assert_eq!(rig.saved("a"), placed, "nothing saved while dragging");
        assert_ne!(rig.primary(), accent, "the drag shows at once");
        assert_eq!(rig.theme_pushes(), sent, "web panes wait for the release");
        let previewed = rig.primary();
        rig.opened
            .shell
            .update(&mut rig.opened.window, ShellView::on_data_changed);
        assert_eq!(rig.primary(), previewed, "other changes keep the preview");
        rig.let_go(to);
        assert_ne!(rig.saved("a"), placed, "saved on release");
        assert!(rig.theme_pushes() > sent, "web panes follow");
    }
}
