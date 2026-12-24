use std::fmt::Display;
use std::path::Path;
use std::rc::Rc;

use gpui::{
    App, AppContext as _, Context, Entity, IntoElement, ParentElement as _, Render, Styled as _,
    Window, WindowOptions, div,
};
use startup::{HaltReport, Input, View};
use ui::{Surface, Theme};

use crate::shell::window::lifecycle::quit_actions::QuitActions;
use crate::shell::window::lifecycle::quitting;
use crate::shell::window::lifecycle::window_memory::APP_ID;

pub(crate) struct HomeRefusal {
    view: Entity<View>,
}

impl HomeRefusal {
    pub(crate) fn new(
        report: HaltReport,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let view = cx.new(|cx| {
            let mut view = View::new(Rc::new(QuitActions(|cx| cx.quit())));
            view.apply(Input::Halted(report), cx);
            view
        });
        Self { view }
    }

    pub(crate) fn report(
        home: &Path,
        error: &dyn Display,
    ) -> HaltReport {
        let message = format!("{}\n{error}", home.display());
        HaltReport::new(message).because("home_unwritable")
    }

    pub(crate) fn already_running(home: &Path) -> HaltReport {
        HaltReport::new(home.display().to_string()).because("already_running")
    }

    pub(crate) fn show(report: HaltReport) {
        gpui_platform::application()
            .with_assets(ui::assets())
            .run(move |cx: &mut App| Self::open(report, cx));
    }

    fn open(
        report: HaltReport,
        cx: &mut App,
    ) {
        if let Err(error) = Self::window(report, cx) {
            tracing::error!(%error, "could not say why Crowbar cannot start");
            return cx.quit();
        }
        cx.activate(true);
    }

    fn window(
        report: HaltReport,
        cx: &mut App,
    ) -> anyhow::Result<()> {
        ui::init(cx)?;
        let options = WindowOptions {
            app_id: Some(APP_ID.to_owned()),
            ..WindowOptions::default()
        };
        let window = cx.open_window(options, |_, cx| cx.new(|cx| Self::new(report, cx)))?;
        quitting::quit_with_window(cx, window.window_id(), |cx| cx.quit());
        Ok(())
    }
}

impl Render for HomeRefusal {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        div()
            .size_full()
            .bg(palette.background())
            .child(self.view.clone())
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn the_window_names_the_folder_and_offers_only_to_quit(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let report = HomeRefusal::report(Path::new("/h/.crowbar"), &"Permission denied");
        let named = HaltReport::new("/h/.crowbar\nPermission denied").because("home_unwritable");
        assert_eq!(report, named);
        let (_, cx) = cx.add_window_view(|_, cx| HomeRefusal::new(report, cx));
        cx.run_until_parked();
        assert!(cx.debug_bounds("startup-message").is_some(), "why");
        assert!(cx.debug_bounds("startup-quit").is_some(), "quit");
        assert_eq!(cx.debug_bounds("startup-open-log"), None, "no log to open");
    }
}
