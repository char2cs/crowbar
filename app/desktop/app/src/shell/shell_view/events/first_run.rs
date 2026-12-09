pub(crate) mod first_run_stage;
pub(crate) mod first_run_state;
mod first_space;
mod space_name;

use std::rc::Rc;
use std::sync::Arc;

use gpui::{AppContext as _, Context, Entity, Window};
use gradient::SpaceTheme;
use sidebar::Requests as _;
use store::Landing;
use themepicker::{PickerEvent, ThemePicker};
use ui::Motion;

use crate::shell::inbox::data_signal;
use crate::shell::inbox::request_queue::send;
use crate::shell::inbox::shell_request::ShellRequest;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::events::first_run::first_run_stage::FirstRunStage;
use crate::shell::shell_view::sidebar::file_tree_flag::refusal;
use crate::shell::window::notice_key::NoticeKey;

impl ShellView {
    pub(crate) fn update_landing(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let landing = self.data.landing();
        self.startup
            .update(cx, |gate, cx| gate.set_content(content_of(landing), cx));
        match landing {
            Landing::Home => self.leave_first_run(cx),
            Landing::Loading => {},
            Landing::FirstRun => self.show_first_run(cx),
        }
    }

    fn show_first_run(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(shown) = self.first_run.view().cloned() {
            return shown.update(cx, oobe::View::changed);
        }
        let (signal, _) = data_signal::callbacks(&self.requests, &self.data_queued);
        let checked = self
            .data
            .system_check(signal)
            .inspect_err(|error| tracing::warn!(%error, "the system check could not start"));
        if let Ok(check) = checked {
            self.stage_first_run(check, cx);
        }
    }

    pub(crate) fn stage_first_run(
        &mut self,
        check: Arc<store::SystemCheck>,
        cx: &mut Context<'_, Self>,
    ) {
        let editor = self.theme_editor(SpaceTheme::default(), cx);
        let spaces = self.data.view(store::Follower::MAIN);
        let parts = oobe::Parts {
            check,
            adding: Rc::new(move |folder: &str| spaces.adding(folder)),
            colors: editor.picker.clone().into(),
        };
        let view: Entity<oobe::View> = cx.new(|_| oobe::View::first_run(parts));
        let events = [
            cx.subscribe(&view, |this, _, event: &oobe::Event, _| {
                send(&this.requests, ShellRequest::FirstRun(*event));
            }),
            cx.subscribe(&editor.picker, Self::preview_picked_theme),
        ];
        self.first_run.open(FirstRunStage {
            view,
            editor,
            _events: events,
        });
        self.apply_space_theme(cx);
        cx.notify();
    }

    fn preview_picked_theme(
        &mut self,
        _: Entity<ThemePicker>,
        event: &PickerEvent,
        cx: &mut Context<'_, Self>,
    ) {
        if matches!(event, PickerEvent::Previewed(_) | PickerEvent::Changed(_)) {
            self.apply_space_theme(cx);
        }
    }

    fn leave_first_run(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(view) = self.first_run.view().cloned() else {
            return;
        };
        let shown = view.read(cx);
        if shown.leaving() {
            return;
        }
        if shown.requested().is_some() {
            self.keep_picked_theme(cx);
        }
        view.update(cx, oobe::View::leave);
    }

    fn keep_picked_theme(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let space = self.data.active_project();
        let picked = self.first_run.picked_theme(cx);
        let (Some(space), Some(theme), Some(settings)) = (space, picked, self.settings_backend())
        else {
            return;
        };
        if let Err(error) = store::save_space_theme(&settings, &space, &theme) {
            self.show_notice(NoticeKey::Command, refusal(&error), cx);
        }
    }

    fn enter_shell(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let now = cx.background_executor().now();
        if self.first_run.close((now, Motion::of(cx))).is_none() {
            return;
        }
        self.welcome_composer(cx);
        self.apply_space_theme(cx);
        cx.notify();
    }

    pub(crate) fn tell_first_run(
        &self,
        reason: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(view) = self.first_run.view() {
            view.update(cx, |view, cx| view.failed(reason.to_owned(), cx));
        }
    }

    pub(crate) fn on_oobe(
        &mut self,
        event: oobe::Event,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            oobe::Event::ChooseFolder => Self::choose_first_folder(window, cx),
            oobe::Event::CreateSpace => self.create_first_space(cx),
            oobe::Event::MoveWindow => window.start_window_move(),
            oobe::Event::Left => self.enter_shell(cx),
            _ => {},
        }
    }
}

fn content_of(landing: Landing) -> startup::Content {
    if landing == Landing::Loading {
        return startup::Content::Loading;
    }
    startup::Content::Ready
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;
    use std::time::Duration;

    use gpui::TestAppContext;
    use gradient::SpaceTheme;

    use super::*;
    use crate::panes::kinds::composer_surface::ComposerSurface;
    use crate::shell::shell_view::test_support::{OTHER, composer};
    use crate::shell::shell_view::tests::{Opened, SPACE, open_started_shell};

    const SETTLED: Duration = Duration::from_secs(5);
    const FADED: Duration = Duration::from_millis(300);

    #[test]
    fn only_a_loading_landing_keeps_the_logo_up() {
        const CASES: [(Landing, startup::Content); 3] = [
            (Landing::Home, startup::Content::Ready),
            (Landing::Loading, startup::Content::Loading),
            (Landing::FirstRun, startup::Content::Ready),
        ];
        for (landing, content) in CASES {
            assert_eq!(content_of(landing), content, "{landing:?}");
        }
    }

    fn wait(
        opened: &mut Opened,
        by: Duration,
    ) {
        opened.window.executor().advance_clock(by);
        opened.window.update(Window::simulate_next_frame);
        opened.window.run_until_parked();
    }

    fn click(
        opened: &mut Opened,
        selector: &'static str,
    ) {
        let bounds = opened.window.debug_bounds(selector).expect(selector);
        opened
            .window
            .simulate_click(bounds.center(), gpui::Modifiers::none());
        wait(opened, SETTLED);
    }

    fn view_of(opened: &Opened) -> Option<Entity<oobe::View>> {
        let shell = opened.shell.clone();
        shell.read_with(&opened.window, |shell, _| shell.first_run.view().cloned())
    }

    fn stage_with_every_tool_installed(
        shell: &mut ShellView,
        _: &mut Window,
        cx: &mut Context<'_, ShellView>,
    ) {
        shell.data.sync_projects();
        let quiet = Arc::new(|| {});
        let check = shell.data.system_check(quiet).expect("a check");
        check.answer_installed();
        shell.stage_first_run(check, cx);
    }

    fn on_the_colour_step(cx: &mut TestAppContext) -> Opened {
        let mut opened = open_started_shell(cx);
        opened.space.select(OTHER);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, stage_with_every_tool_installed);
        wait(&mut opened, SETTLED);
        click(&mut opened, "oobe-start");
        click(&mut opened, "oobe-continue");
        let folder = oobe::ChosenFolder {
            path: "/work/acme".into(),
            name: "acme".into(),
        };
        let view = view_of(&opened).expect("first run");
        view.update(&mut opened.window, |view, cx| view.set_folder(folder, cx));
        wait(&mut opened, SETTLED);
        click(&mut opened, "oobe-continue");
        assert!(opened.window.debug_bounds("oobe-colors").is_some());
        opened
    }

    fn land(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[OTHER, SPACE]);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn the_theme_editor_fits_the_full_height_panel_without_scrolling(cx: &mut TestAppContext) {
        let mut opened = on_the_colour_step(cx);
        let tall = gpui::size(gpui::px(1283.0), gpui::px(800.0));
        opened.window.simulate_resize(tall);
        wait(&mut opened, SETTLED);
        let mut at = |selector| opened.window.debug_bounds(selector).expect(selector);
        let (header, card) = (at("stage-header"), at("theme-card"));
        let start = at("oobe-start");
        assert!(card.top() >= header.bottom(), "{card:?} under {header:?}");
        assert!(card.bottom() <= start.top(), "{card:?} over {start:?}");
    }

    #[gpui::test]
    fn the_new_space_gets_the_picked_theme_and_ends_first_run(cx: &mut TestAppContext) {
        let mut opened = on_the_colour_step(cx);
        let field = opened
            .window
            .debug_bounds("theme-field")
            .expect("the field");
        let at = field.origin + gpui::point(gpui::px(300.0), gpui::px(171.0));
        opened.window.simulate_click(at, gpui::Modifiers::none());
        wait(&mut opened, SETTLED);
        let shell = opened.shell.clone();
        let picked = shell.read_with(&opened.window, |shell, cx| {
            shell.first_run.picked_theme(cx).expect("up")
        });
        assert_ne!(picked, SpaceTheme::default(), "a colour was picked");
        let unsaved = shell.update(&mut opened.window, |shell, _| {
            store::space_theme(&shell.settings_backend().unwrap(), OTHER)
        });
        assert_eq!(unsaved, SpaceTheme::default(), "nothing before the space");
        click(&mut opened, "oobe-start");
        land(&mut opened);
        assert!(view_of(&opened).is_some(), "fading out");
        wait(&mut opened, FADED);
        assert!(view_of(&opened).is_none(), "ended");
        let (active, saved) = shell.update(&mut opened.window, |shell, _| {
            let settings = shell.settings_backend().unwrap();
            let active = shell.data.active_project();
            (active, store::space_theme(&settings, OTHER))
        });
        assert_eq!(active.as_deref(), Some(OTHER));
        assert_eq!(saved, picked);
    }

    fn refuse_the_space(
        shell: &mut ShellView,
        window: &mut Window,
        cx: &mut Context<'_, ShellView>,
    ) {
        let refused = store::Outcome::Refused {
            title: "Space not made".into(),
            reason: "the folder is taken".into(),
        };
        shell.on_data_outcome(refused, window, cx);
    }

    #[gpui::test]
    fn a_refused_space_creation_is_reported_in_first_run(cx: &mut TestAppContext) {
        let mut opened = on_the_colour_step(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, refuse_the_space);
        wait(&mut opened, SETTLED);
        assert!(opened.window.debug_bounds("oobe-failure").is_some());
    }

    #[gpui::test]
    fn a_failed_command_is_reported_in_first_run(cx: &mut TestAppContext) {
        let mut opened = on_the_colour_step(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let failed = store::Outcome::Failed("the daemon is gone".into());
            shell.on_data_outcome(failed, window, cx);
        });
        wait(&mut opened, SETTLED);
        assert!(opened.window.debug_bounds("oobe-failure").is_some());
    }

    fn view_an_empty_paired_host(
        shell: &mut ShellView,
        _: &mut Window,
        cx: &mut Context<'_, ShellView>,
    ) {
        shell.data.sync_projects();
        shell.data.pair_empty_host("box");
        let chosen = sidebar::Command::SelectHost(sidebar::HostId::from("box"));
        sidebar::Sink::dispatch(&shell.data.commands(store::Follower::MAIN), chosen).unwrap();
        shell.on_data_changed(cx);
    }

    #[gpui::test]
    fn an_empty_paired_host_lands_home_where_its_note_can_be_reached(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, view_an_empty_paired_host);
        wait(&mut opened, SETTLED);
        assert!(view_of(&opened).is_none(), "no first run");
        assert!(opened.window.debug_bounds("shell-sidebar").is_some());
        opened
            .window
            .update(|_, cx| cx.set_global(Motion::reduced()));
        click(&mut opened, "space-button");
        assert!(opened.window.debug_bounds("overview-host-note").is_some());
    }

    #[gpui::test]
    fn a_halt_over_first_run_leaves_nothing_of_it_drawn(cx: &mut TestAppContext) {
        let mut opened = on_the_colour_step(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let halted = startup::Input::Halted(startup::HaltReport::new("disk full"));
            shell.startup.update(cx, |gate, cx| gate.apply(halted, cx));
        });
        wait(&mut opened, SETTLED);
        assert!(opened.window.debug_bounds("startup-why").is_some());
        assert_eq!(opened.window.debug_bounds("oobe-colors"), None);
    }

    #[gpui::test]
    fn the_composer_after_first_run_is_the_welcome_one(cx: &mut TestAppContext) {
        let mut opened = on_the_colour_step(cx);
        assert!(composer(&opened, OTHER).is_none(), "none while it is up");
        land(&mut opened);
        assert!(composer(&opened, OTHER).is_none(), "none while it fades");
        wait(&mut opened, FADED);
        let (_, params) = composer(&opened, OTHER).expect("first run left");
        assert_eq!(ComposerSurface::of(&params), Some(ComposerSurface::Welcome));
    }
}
