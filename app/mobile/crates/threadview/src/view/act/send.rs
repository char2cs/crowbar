use gpui::Context;
use sheet::{Request, Tick};
use sidebar::{Command, Error};
use ui::{ToastContent, ToastKind, ToastLifetime};

use crate::view::View;
use crate::view::event::Event;

impl View {
    pub(crate) fn send(
        &mut self,
        command: Command,
        cx: &mut Context<'_, Self>,
    ) {
        let removes = matches!(command, Command::DeleteProject(_));
        let sent = self.commands.dispatch(command);
        if removes && sent.is_ok() {
            Self::feel(Tick::Success, cx);
        }
        self.report(sent, cx);
        self.refresh(cx);
    }

    pub(crate) fn report(
        &mut self,
        sent: Result<(), Error>,
        cx: &mut Context<'_, Self>,
    ) {
        if let Err(error) = sent {
            let (title, reason) = words(error);
            self.refuse(title, reason, cx);
        }
    }

    pub(crate) fn refuse(
        &mut self,
        title: Option<String>,
        reason: String,
        cx: &mut Context<'_, Self>,
    ) {
        let content = ToastContent::new(ToastKind::Error, reason);
        let content = match title {
            Some(title) => content.titled(title),
            None => content,
        };
        self.toast(content, cx);
    }

    pub(crate) fn toast(
        &mut self,
        content: ToastContent,
        cx: &mut Context<'_, Self>,
    ) {
        self.toasts.update(cx, |toasts, cx| {
            toasts.push(content, ToastLifetime::Auto, cx);
        });
    }

    pub(crate) fn feel(
        tick: Tick,
        cx: &mut Context<'_, Self>,
    ) {
        Self::ask(Request::Tick { tick }, cx);
    }

    pub(crate) fn ask(
        request: Request,
        cx: &mut Context<'_, Self>,
    ) {
        cx.emit(Event::Ask(Box::new(request)));
    }
}

pub(crate) fn words(error: Error) -> (Option<String>, String) {
    match error {
        Error::Refused { reason } => (None, reason),
        Error::Failed { title, reason } => (Some(title), reason),
        error => {
            tracing::warn!(%error, "a command from the lists failed");
            (None, error.to_string())
        },
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn what_goes_wrong_is_said_in_the_words_it_came_with(cx: &mut TestAppContext) {
        let screen = Screen::at_home(cx);
        let failed = Error::Failed {
            title: "Couldn't move".to_owned(),
            reason: "It is gone".to_owned(),
        };
        let refused = Error::Refused {
            reason: "It has changes".to_owned(),
        };
        let cases = [(Ok(()), 0), (Err(refused), 1), (Err(failed), 2)];
        for (sent, said) in cases {
            screen
                .view
                .update(screen.cx, |view, cx| view.report(sent, cx));
            let shown = screen
                .toasts
                .read_with(screen.cx, |toasts, _| toasts.shown());
            assert_eq!(shown.len(), said, "{shown:?}");
        }
    }
}
