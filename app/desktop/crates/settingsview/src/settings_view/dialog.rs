mod dialog_requested;
mod permissions;
mod review;

use gpui::{Context, Window};
use settings::{Effect, ReviewPurpose};

use crate::interaction::DialogContent;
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
        let Some(asked) = effect.as_ref().and_then(DialogRequested::of) else {
            return effect;
        };
        let (extension, content) = match asked {
            DialogRequested::Permissions(extension) => (extension, DialogContent::Permissions),
            DialogRequested::Review(extension, purpose) => {
                let content = self.reviewed(&extension, purpose)?;
                (extension, content)
            },
        };
        self.dialog = Some(OpenedDialog {
            content,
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
    ) -> Option<DialogContent> {
        let review = self.records.review(extension, purpose);
        if review.is_none() {
            self.notice = Some(format!("{extension} can no longer be reviewed."));
        }
        Some(DialogContent::Review(ShownReview::new(review?)))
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
        self.dialog = self.dialog.take().and_then(|opened| self.kept(opened));
        self.sync_webview();
    }

    fn kept(
        &self,
        mut opened: OpenedDialog,
    ) -> Option<OpenedDialog> {
        if self.state.page()?.id() != &opened.page || self.host() != opened.host {
            return None;
        }
        match &mut opened.content {
            DialogContent::Permissions => {
                self.records.permissions(&opened.extension)?;
            },
            DialogContent::Review(shown) => {
                let purpose = shown.review.purpose;
                shown.follow(self.records.review(&opened.extension, purpose)?);
            },
        }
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
