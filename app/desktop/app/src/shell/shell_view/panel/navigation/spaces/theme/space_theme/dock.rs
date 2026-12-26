#[cfg(test)]
mod tests {
    use gpui::{Hsla, TestAppContext};
    use sidebar::DockSide;
    use ui::{Surface, Theme};

    use super::super::tests::save;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::test_support::{Opened, open_started_shell, register_chat};
    use gpui::App;
    use gradient::SpaceTheme;

    fn chrome_ink(opened: &mut Opened) -> Hsla {
        opened
            .window
            .update(|window, cx| Theme::of(window, cx).palette(Surface::Chrome).foreground())
    }

    fn dock(
        opened: &mut Opened,
        side: DockSide,
    ) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.set_sidebar_side(side, cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn the_chrome_is_written_for_the_edge_the_sidebar_is_docked_to(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        opened.window.update(|window, cx| {
            let dark = Theme::of(window, cx).with_mode(ui::ThemeMode::Dark);
            dark.install(cx);
        });
        let mut theme = SpaceTheme::default();
        theme.field_mut().place(gradient::Point::new(121.0, 84.0));
        theme.field_mut().add();
        theme.set_opacity(0.8);
        save(&mut opened, "a", &theme);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&["a"]);
        });
        opened.window.run_until_parked();
        let on_the_left = chrome_ink(&mut opened);
        dock(&mut opened, DockSide::Right);
        let on_the_right = chrome_ink(&mut opened);
        assert!(
            (on_the_left.l - on_the_right.l).abs() > 0.5,
            "{on_the_left:?} {on_the_right:?}"
        );
    }

    fn sidebar_edge(opened: &mut Opened) -> gpui::Point<gpui::Pixels> {
        let read = |shell: &ShellView, cx: &App| shell.sidebar.read(cx).preferences().width;
        let width = opened.shell.read_with(&opened.window, read);
        gpui::point(gpui::px(width), gpui::px(300.0))
    }

    fn drag_the_sidebar_to(
        opened: &mut Opened,
        x: f32,
    ) {
        let from = sidebar_edge(opened);
        let to = gpui::point(gpui::px(x), from.y);
        let (left, none) = (gpui::MouseButton::Left, gpui::Modifiers::none());
        opened.window.simulate_mouse_down(from, left, none);
        opened.window.simulate_mouse_move(to, left, none);
        opened.window.simulate_mouse_up(to, left, none);
        opened.window.run_until_parked();
        assert_eq!(sidebar_edge(opened).x, to.x, "resized");
    }

    fn behind_the_sidebar(opened: &mut Opened) -> Hsla {
        opened.window.update(|window, cx| {
            Theme::of(window, cx)
                .palette(Surface::Chrome)
                .sidebar_solid()
        })
    }

    #[gpui::test]
    fn the_chrome_is_written_again_for_the_width_the_sidebar_is_left_at(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        let mut theme = SpaceTheme::default();
        theme.field_mut().place(gradient::Point::new(121.0, 84.0));
        theme.field_mut().add();
        theme.set_opacity(0.8);
        save(&mut opened, "a", &theme);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&["a"]);
        });
        opened.window.run_until_parked();
        let narrow = behind_the_sidebar(&mut opened);
        drag_the_sidebar_to(&mut opened, 560.0);
        assert_ne!(behind_the_sidebar(&mut opened), narrow);
    }
}
