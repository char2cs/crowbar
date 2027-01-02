use std::rc::Rc;

use daemonapi::FakeDaemon;
use gpui::{
    Bounds, Context, Hsla, Modifiers, MouseButton, Pixels, Point, TestAppContext, Window, point, px,
};
use gradient::SpaceTheme;
use settings::{Key, Read as _, Value};
use sidebar::{Command, ProjectId, Sink as _};
use store::SettingsAdapter;
use ui::{Surface, Theme, ThemeMode};

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::test_support::{Opened, open_shell_to, open_started_shell};
use crate::system::test_support::RecordingHaptics;

const REFUSAL: &str = r#"{"success":false,"error":"this theme is damaged and cannot be read"}"#;
const PATIENCE: usize = 1000;

pub(super) struct Rig {
    pub(super) opened: Opened,
    pub(super) haptics: Rc<RecordingHaptics>,
}

pub(super) fn rig(cx: &mut TestAppContext) -> Rig {
    let mut opened = open_started_shell(cx);
    let haptics = Rc::new(RecordingHaptics::default());
    let ticking = Rc::clone(&haptics);
    opened.shell.update(&mut opened.window, |shell, _| {
        shell.ports.haptics = ticking;
    });
    Rig { opened, haptics }
}

pub(super) fn spaces(cx: &mut TestAppContext) -> Rig {
    let mut rig = rig(cx);
    rig.opened.shell.update(&mut rig.opened.window, |shell, _| {
        shell.data.list_projects(&["a", "b"]);
    });
    rig.opened.window.run_until_parked();
    rig
}

pub(super) fn refusing(cx: &mut TestAppContext) -> Rig {
    let daemon = FakeDaemon::shared();
    daemon.answer(("PATCH", "/v1/spaces/a"), 400, REFUSAL);
    let (mut opened, _) = open_shell_to(cx, &daemon);
    opened.shell.update(&mut opened.window, |shell, _| {
        shell.data.list_projects(&["a"]);
    });
    opened.window.run_until_parked();
    Rig {
        opened,
        haptics: Rc::default(),
    }
}

pub(super) fn coloured() -> SpaceTheme {
    let mut theme = SpaceTheme::default();
    theme.field_mut().place(gradient::Point::new(300.0, 171.0));
    theme
}

fn ask_to_edit(
    shell: &mut ShellView,
    window: &mut Window,
    cx: &mut Context<'_, ShellView>,
) {
    shell.on_sidebar_command(&Command::EditTheme, window, cx);
}

fn settings_of(
    shell: &mut ShellView,
    _: &mut Context<'_, ShellView>,
) -> SettingsAdapter {
    shell.settings_backend().expect("settings")
}

pub(super) fn mode_written(
    shell: &mut ShellView,
    cx: &mut Context<'_, ShellView>,
) -> (Option<Value>, ThemeMode) {
    let stored = settings_of(shell, cx).get(&Key::new("themeMode"));
    (stored, Theme::app(cx).mode())
}

impl Rig {
    pub(super) fn receive(
        &mut self,
        space: &str,
        theme: &SpaceTheme,
    ) {
        let theme = store::theme_text(theme).expect("a text");
        self.opened
            .shell
            .update(&mut self.opened.window, |shell, _| {
                shell.data.paint_project(space, &theme);
            });
        self.opened.window.run_until_parked();
    }

    pub(super) fn is_dotted(&mut self) -> bool {
        self.opened.window.debug_bounds("theme-primary").is_some()
    }

    pub(super) fn notices(&self) -> usize {
        self.opened
            .shell
            .read_with(&self.opened.window, |shell, cx| {
                shell.notices.read(cx).len()
            })
    }

    pub(super) fn hear_the_refusal(&mut self) {
        let said = self.notices();
        for _ in 0..PATIENCE {
            self.opened.streams.block_on(tokio::task::yield_now());
            self.opened.window.run_until_parked();
            if self.notices() > said {
                return;
            }
        }
        panic!("nothing was said");
    }

    pub(super) fn edit_theme(&mut self) {
        self.opened
            .shell
            .update_in(&mut self.opened.window, ask_to_edit);
        self.opened.window.run_until_parked();
    }

    pub(super) fn card(&mut self) -> Option<Bounds<Pixels>> {
        self.opened.window.debug_bounds("theme-card")
    }

    pub(super) fn click_at(
        &mut self,
        at: Point<Pixels>,
    ) {
        self.opened.window.simulate_click(at, Modifiers::none());
        self.opened.window.run_until_parked();
    }

    pub(super) fn bounds(
        &mut self,
        selector: &'static str,
    ) -> Bounds<Pixels> {
        self.opened.window.debug_bounds(selector).expect(selector)
    }

    pub(super) fn click(
        &mut self,
        selector: &'static str,
    ) {
        let at = self.bounds(selector).center();
        self.click_at(at);
    }

    pub(super) fn place_a_dot(&mut self) {
        let field = self.bounds("theme-field");
        self.click_at(field.origin + point(px(300.0), px(171.0)));
    }

    pub(super) fn in_field(
        &mut self,
        x: f32,
        y: f32,
    ) -> Point<Pixels> {
        self.bounds("theme-field").origin + point(px(x), px(y))
    }

    pub(super) fn drag(
        &mut self,
        from: Point<Pixels>,
        to: Point<Pixels>,
    ) {
        let none = Modifiers::none();
        self.opened
            .window
            .simulate_mouse_down(from, MouseButton::Left, none);
        self.opened
            .window
            .simulate_mouse_move(to, MouseButton::Left, none);
        self.opened.window.run_until_parked();
    }

    pub(super) fn let_go(
        &mut self,
        at: Point<Pixels>,
    ) {
        self.opened
            .window
            .simulate_mouse_up(at, MouseButton::Left, Modifiers::none());
        self.opened.window.run_until_parked();
    }

    pub(super) fn theme_pushes(&self) -> usize {
        let calls = self.opened.mock.calls();
        let themed = |call: &&webview::Call| matches!(call, webview::Call::Eval { script, .. } if script.contains("positive"));
        calls.iter().filter(themed).count()
    }

    pub(super) fn saved(
        &mut self,
        space: &str,
    ) -> SpaceTheme {
        self.opened
            .shell
            .read_with(&self.opened.window, |shell, _| {
                shell.stored_theme(space).read()
            })
    }

    pub(super) fn primary(&mut self) -> Hsla {
        self.opened
            .window
            .update(|window, cx| Theme::of(window, cx).palette(Surface::Window).primary())
    }

    pub(super) fn select(
        &mut self,
        space: &str,
    ) {
        let select = Command::SelectProject(ProjectId::from(space));
        let commands = self
            .opened
            .shell
            .read_with(&self.opened.window, |shell, _| {
                shell.data.commands(store::Follower::MAIN)
            });
        commands.dispatch(select).expect("selected");
        self.opened.window.run_until_parked();
    }
}
