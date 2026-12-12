mod card;
mod closing;
mod dismissal;
mod geometry;
mod header;
mod look;
#[cfg(test)]
mod test_support;

use gpui::{Context, EventEmitter, FocusHandle, SharedString, Task, WeakFocusHandle};
use protocol::PaneId;

use crate::shell::dialogs::modal_attribution::ModalAttribution;
use crate::shell::dialogs::modal_size::ModalSize;
use crate::shell::dialogs::pane_modal::dismissal::Dismissal;
use crate::shell::dialogs::pane_modal_event::PaneModalEvent;

pub(crate) struct PaneModal {
    pane: PaneId,
    attribution: ModalAttribution,
    title: SharedString,
    size: ModalSize,
    wanted: u16,
    busy: bool,
    dismissal: Dismissal,
    needs_approval: bool,
    back: Option<WeakFocusHandle>,
    force_close: Option<Task<()>>,
}

impl EventEmitter<PaneModalEvent> for PaneModal {}

impl PaneModal {
    #[cfg_attr(
        not(test),
        expect(
            dead_code,
            reason = "the modal runner that opens an extension's declared modal lands next"
        )
    )]
    pub(crate) fn new(
        pane: PaneId,
        attribution: ModalAttribution,
        title: &str,
        size: ModalSize,
    ) -> Self {
        Self {
            pane,
            attribution,
            title: title.to_owned().into(),
            size,
            wanted: 0,
            busy: false,
            dismissal: Dismissal::Immediate,
            needs_approval: false,
            back: None,
            force_close: None,
        }
    }

    pub(crate) fn returning_to(
        mut self,
        back: Option<&FocusHandle>,
    ) -> Self {
        self.back = back.map(FocusHandle::downgrade);
        self
    }

    pub(crate) fn back(&self) -> Option<FocusHandle> {
        self.back.as_ref()?.upgrade()
    }

    pub(crate) fn pane(&self) -> &PaneId {
        &self.pane
    }

    pub(crate) fn fit(
        &mut self,
        wanted: u32,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let wanted = u16::try_from(wanted).unwrap_or(u16::MAX);
        let changed = std::mem::replace(&mut self.wanted, wanted) != wanted;
        if changed {
            cx.notify();
        }
        changed
    }

    pub(crate) fn set_title(
        &mut self,
        title: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if self.title.as_ref() == title {
            return;
        }
        self.title = title.to_owned().into();
        cx.notify();
    }

    #[cfg_attr(
        not(test),
        expect(
            dead_code,
            reason = "the modal.setBusy frame that calls it lands with the page SDK frames"
        )
    )]
    pub(crate) fn work_started(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.busy = true;
        cx.notify();
    }

    #[cfg_attr(
        not(test),
        expect(
            dead_code,
            reason = "the modal.setBusy frame that calls it lands with the page SDK frames"
        )
    )]
    pub(crate) fn work_finished(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.busy = false;
        cx.notify();
    }

    #[cfg_attr(
        not(test),
        expect(
            dead_code,
            reason = "the needs-approval page answer that calls it lands with the page SDK frames"
        )
    )]
    pub(crate) fn needs_approval(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.needs_approval = true;
        cx.notify();
    }

    pub(crate) fn heading_text(&self) -> String {
        if !self.needs_approval {
            return self.title.to_string();
        }
        format!(
            "{} needs approval in Settings › Extensions",
            self.attribution.extension
        )
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::dialogs::pane_modal::test_support::{heard_from, modal};

    #[gpui::test]
    fn the_header_names_the_page_title_until_the_extension_needs_approval(cx: &mut TestAppContext) {
        let (view, _, cx) = heard_from(cx, modal());
        let text =
            |cx: &mut gpui::VisualTestContext| view.read_with(cx, |modal, _| modal.heading_text());
        assert_eq!(text(cx), "Discard worktree");
        view.update(cx, |modal, cx| modal.set_title("Delete repository", cx));
        assert_eq!(text(cx), "Delete repository");
        view.update(cx, PaneModal::needs_approval);
        assert_eq!(text(cx), "Git needs approval in Settings › Extensions");
    }

    #[gpui::test]
    fn a_page_height_is_kept_as_asked_and_reports_only_a_change(cx: &mut TestAppContext) {
        let (view, _, cx) = heard_from(cx, modal());
        let fit = |wanted: u32, cx: &mut gpui::VisualTestContext| {
            view.update(cx, |modal, cx| modal.fit(wanted, cx))
        };
        assert!(fit(300, cx), "first ask");
        assert!(!fit(300, cx), "same ask");
        assert!(fit(u32::MAX, cx), "clamped");
    }
}
