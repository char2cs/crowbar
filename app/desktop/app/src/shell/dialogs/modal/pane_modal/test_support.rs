use std::cell::RefCell;
use std::rc::Rc;

use gpui::{App, Entity, TestAppContext, VisualTestContext};
use protocol::PaneId;

use crate::shell::dialogs::modal::modal_attribution::ModalAttribution;
use crate::shell::dialogs::modal::modal_size::ModalSize;
use crate::shell::dialogs::modal::pane_modal::PaneModal;
use crate::shell::dialogs::modal::pane_modal_event::PaneModalEvent;

pub(super) type Heard = Rc<RefCell<Vec<PaneModalEvent>>>;

pub(super) fn modal() -> PaneModal {
    let attribution = ModalAttribution {
        extension: "Git".into(),
        host: Some("devbox".into()),
    };
    PaneModal::new(
        PaneId::new("m").unwrap(),
        attribution,
        "Discard worktree",
        ModalSize::Small,
    )
}

pub(super) fn asking_modal() -> PaneModal {
    let mut held = modal();
    held.page_handles_dismiss();
    held
}

pub(super) fn heard_from(
    cx: &mut TestAppContext,
    held: PaneModal,
) -> (Entity<PaneModal>, Heard, &mut VisualTestContext) {
    cx.update(|cx| ui::init(cx).unwrap_or_else(|error| panic!("{error}")));
    let (view, cx) = cx.add_window_view(|_, _| held);
    let heard = Rc::new(RefCell::new(Vec::new()));
    let sink = Rc::clone(&heard);
    let record = move |_, event: &PaneModalEvent, _: &mut App| {
        sink.borrow_mut().push(*event);
    };
    cx.update(|_, cx| cx.subscribe(&view, record).detach());
    cx.run_until_parked();
    (view, heard, cx)
}
