mod dialog_requested;
mod review;

use gpui::{Context, Window};
use settings::{Effect, ReviewPurpose};

use crate::interaction::OpenedDialog;
use crate::interaction::ShownReview;
use crate::settings_view::SettingsView;
use crate::settings_view::dialog::dialog_requested::DialogRequested;

impl SettingsView {
    pub(super) fn open_dialog(
        &mut self,
        effect: Option<Effect>,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Option<Effect> {
        let Some(DialogRequested { extension, purpose }) =
            effect.as_ref().and_then(DialogRequested::of)
        else {
            return effect;
        };
        self.answered = None;
        self.dialog = Some(OpenedDialog {
            shown: self.reviewed(&extension, purpose)?,
            extension,
            page: self.state.page()?.id().clone(),
            host: self.host(),
            back: window.focused(cx),
        });
        None
    }

    fn reviewed(
        &mut self,
        extension: &str,
        purpose: ReviewPurpose,
    ) -> Option<ShownReview> {
        let review = self.records.review(extension, purpose);
        if review.is_none() {
            self.notice = Some(format!("{extension} can no longer be reviewed."));
        }
        Some(ShownReview::new(review?))
    }

    pub(super) fn close_dialog(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<Effect> {
        let back = self.dialog.take()?.back?;
        window.focus(&back, cx);
        None
    }

    pub(super) fn settle(&mut self) {
        let opened = self.dialog.take().or_else(|| self.outdated());
        self.dialog = opened.and_then(|opened| self.kept(opened));
        self.sync_webview();
    }

    fn outdated(&mut self) -> Option<OpenedDialog> {
        let answered = self.answered.as_ref()?;
        let seen = &answered.shown.review;
        let current = self.records.review(&answered.extension, seen.purpose)?;
        let refused = current.refused_answer.as_ref() == Some(&seen.reviewed);
        refused.then(|| self.answered.take()).flatten()
    }

    fn kept(
        &self,
        mut opened: OpenedDialog,
    ) -> Option<OpenedDialog> {
        if self.state.page()?.id() != &opened.page || self.host() != opened.host {
            return None;
        }
        let purpose = opened.shown.review.purpose;
        let current = self.records.review(&opened.extension, purpose)?;
        opened.shown.follow(current);
        Some(opened)
    }

    fn host(&self) -> Option<String> {
        self.state.engine_host().map(|host| host.id.clone())
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{EXTENSION_RECORDS, RecordAction};

    use crate::interaction::Intent;
    use crate::test_support::{inspect, open, run};

    #[gpui::test]
    fn a_review_that_cannot_be_given_says_so_and_opens_nothing(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "extensions");
        let gone = Intent::RunRecord {
            source: EXTENSION_RECORDS.to_owned(),
            record: "gone".to_owned(),
            action: RecordAction::text("review", "Review"),
        };
        run(&harness, gone, cx);
        assert!(inspect(&harness, cx, |view| view.dialog.is_none()));
        assert_eq!(
            inspect(&harness, cx, |view| view.notice.clone()).as_deref(),
            Some("gone can no longer be reviewed.")
        );
    }
}
