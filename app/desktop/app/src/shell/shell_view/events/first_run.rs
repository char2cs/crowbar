mod first_space;
pub(crate) mod landing;
mod local_host;

use std::rc::Rc;

use gpui::{AppContext as _, Context, Entity, Window};
use sidebar::{Requests as _, SpaceList as _};

use crate::shell::inbox::data_signal;
use crate::shell::inbox::request_queue::send;
use crate::shell::inbox::shell_request::ShellRequest;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::events::first_run::landing::{Landing, landing_for};
use crate::shell::shell_view::events::first_run::local_host::LocalHost;

impl ShellView {
    pub(crate) fn update_landing(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let view = self.data.view();
        let reads = (view.sync(), self.data.projects_load());
        let local = self.local_presence();
        let landing = landing_for(view.projects().len(), reads, local);
        self.startup
            .update(cx, |gate, cx| gate.set_content(content_of(landing), cx));
        match landing {
            Landing::Home => self.leave_first_run(cx),
            Landing::Loading => {},
            Landing::FirstRun => self.show_first_run(cx),
        }
    }

    fn local_presence(&self) -> LocalHost {
        if self.data.has_local_host() {
            return LocalHost::Present;
        }
        LocalHost::Absent
    }

    fn show_first_run(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(shown) = &self.first_run {
            return shown.update(cx, oobe::View::changed);
        }
        let Some(oobe) = self.first_run_view(cx) else {
            return;
        };
        self.subscriptions
            .push(cx.subscribe(&oobe, |this, _, event: &oobe::Event, _| {
                send(&this.requests, ShellRequest::FirstRun(*event));
            }));
        self.first_run = Some(oobe);
        cx.notify();
    }

    pub(crate) fn first_run_view(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Option<Entity<oobe::View>> {
        let (signal, _) = data_signal::callbacks(&self.requests, &self.data_queued);
        let check = self
            .data
            .system_check(signal)
            .inspect_err(|error| tracing::warn!(%error, "the system check could not start"))
            .ok()?;
        let view = self.data.view();
        let adding = Rc::new(move |folder: &str| view.adding(folder));
        Some(cx.new(|_| oobe::View::first_run(check, adding)))
    }

    fn leave_first_run(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.first_run.take().is_none() {
            return;
        }
        self.welcome_composer(cx);
        cx.notify();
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
    use super::*;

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
}
