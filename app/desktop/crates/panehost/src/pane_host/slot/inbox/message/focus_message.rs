use std::sync::Arc;

use webview::{PageEvent, PageHandler};

use crate::pane_host::slot::holder::owner::Owner;
use crate::pane_host::slot::inbox::host::frame_kind::FrameKind;
use crate::pane_host::slot::inbox::host::host_report::HostReport;
use crate::pane_host::slot::inbox::inbound::Inbound;

const FOCUS_KIND: &str = "shell.focus";

pub(crate) fn press_handler(
    inner: Option<PageHandler>,
    owner: Owner,
    sink: async_channel::Sender<Inbound>,
) -> PageHandler {
    Arc::new(move |event| on_page(inner.as_ref(), &owner, &sink, event))
}

fn on_page(
    inner: Option<&PageHandler>,
    owner: &Owner,
    sink: &async_channel::Sender<Inbound>,
    event: PageEvent,
) -> bool {
    match event {
        PageEvent::Pressed => {
            inner.map(|handler| handler(PageEvent::Pressed));
            report(owner, sink, HostReport::Pressed)
        },
        PageEvent::PointerMoved { x, y } => report(owner, sink, HostReport::PointerMoved { x, y }),
        PageEvent::Failed(reason) => report(owner, sink, HostReport::Failed(reason)),
        PageEvent::Ended => report(owner, sink, HostReport::Ended),
        event => inner.is_none_or(|handler| handler(event)),
    }
}

fn report(
    owner: &Owner,
    sink: &async_channel::Sender<Inbound>,
    report: HostReport,
) -> bool {
    let Some(pane) = owner.current() else {
        return true;
    };
    if sink.try_send(Inbound::host(pane, report)).is_err() {
        tracing::debug!("pane host inbox is full or closed; dropping a page report");
    }
    true
}

pub(crate) fn is_focus_frame(text: &str) -> bool {
    text.contains(FOCUS_KIND)
        && serde_json::from_str::<FrameKind<'_>>(text).is_ok_and(|frame| frame.kind == FOCUS_KIND)
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    #[test]
    fn a_press_or_a_move_on_a_page_is_reported_for_its_pane_and_other_events_pass_through() {
        let pane = PaneId::new("p1").unwrap();
        let owner = Owner::default();
        owner.assign(pane.clone());
        let (sink, inbox) = async_channel::unbounded();
        let inner: PageHandler = Arc::new(|event| event != PageEvent::Title("veto".into()));
        let handler = press_handler(Some(inner), owner, sink);
        let answers = [
            handler(PageEvent::Pressed),
            handler(PageEvent::Title("veto".into())),
            handler(PageEvent::PointerMoved { x: 2.0, y: 90.0 }),
            handler(PageEvent::Failed("no portal".into())),
            handler(PageEvent::Ended),
        ];
        let reported: Vec<Inbound> = std::iter::from_fn(|| inbox.try_recv().ok()).collect();
        let moved = HostReport::PointerMoved { x: 2.0, y: 90.0 };
        assert_eq!(answers, [true, false, true, true, true], "the inner answer");
        assert_eq!(
            reported,
            [
                Inbound::host(pane.clone(), HostReport::Pressed),
                Inbound::host(pane.clone(), moved),
                Inbound::host(pane.clone(), HostReport::Failed("no portal".into())),
                Inbound::host(pane, HostReport::Ended)
            ]
        );
    }

    #[test]
    fn only_a_focus_frame_reads_as_one() {
        let cases = [
            (r#"{"sdk":1,"kind":"shell.focus"}"#, true),
            (r#"{"sdk":1,"kind":"shell.hover","hovered":true}"#, false),
            (
                r#"{"sdk":1,"kind":"pane.setTitle","title":"shell.focus"}"#,
                false,
            ),
            ("not json shell.focus", false),
        ];
        for (text, expected) in cases {
            assert_eq!(is_focus_frame(text), expected, "{text}");
        }
    }
}
