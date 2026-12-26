use std::path::PathBuf;
use std::sync::Arc;

use webview::{PageEvent, PageHandler};

use crate::pane_host::slot::holder::owner::Owner;
use crate::pane_host::slot::inbox::host::host_report::HostReport;
use crate::pane_host::slot::inbox::inbound::Inbound;
use crate::scheme::DroppedFiles;

type Sink = async_channel::Sender<Inbound>;

pub(crate) fn drop_handler(
    inner: Option<PageHandler>,
    owner: Owner,
    to: (Sink, Option<DroppedFiles>),
) -> PageHandler {
    Arc::new(move |event| match event {
        PageEvent::FilesDropped { paths, x, y } => take_drop(&owner, &to, paths, (x, y)),
        other => inner.as_ref().is_none_or(|handler| handler(other)),
    })
}

fn take_drop(
    owner: &Owner,
    to: &(Sink, Option<DroppedFiles>),
    paths: Vec<PathBuf>,
    at: (f64, f64),
) -> bool {
    let Some(pane) = owner.current() else {
        return true;
    };
    let (sink, grants) = to;
    if let Some(grants) = grants {
        grants.grant(&pane, &paths);
    }
    let (x, y) = at;
    let dropped = HostReport::FilesDropped { paths, x, y };
    if sink.try_send(Inbound::host(pane, dropped)).is_err() {
        tracing::debug!("pane host inbox is full or closed; dropping a file drop");
    }
    true
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, ShellFrame};

    use super::*;
    use crate::catalog::PaneLifecycle;
    use crate::pane_host::slot::HostEvent;
    use crate::test_support::{Fixture, browser_at, fixture, frames_sent, instance, pane_type};

    fn dropped() -> PageEvent {
        let paths = vec![PathBuf::from("/tmp/a b.rs"), PathBuf::from("/tmp/c.rs")];
        PageEvent::FilesDropped {
            paths,
            x: 12.5,
            y: 40.0,
        }
    }

    fn drop_on(
        f: &mut Fixture,
        pane: &str,
    ) -> Vec<HostEvent> {
        let view = f.view_of(pane);
        f.mock.simulate_page(view, dropped()).unwrap();
        f.delivered()
    }

    fn shown(pane: &str) -> Fixture {
        let mut f = fixture();
        f.host
            .registry_mut()
            .register(pane_type("core.browser", PaneLifecycle::KeepAlive))
            .unwrap();
        let shown = match pane {
            "b1" => browser_at(pane, "https://a.test/"),
            _ => instance(pane, "core.chat"),
        };
        f.sync(&[shown], &[pane], Some(pane));
        f
    }

    fn handed(f: &Fixture) -> Vec<ShellFrame> {
        frames_sent(&f.mock)
            .into_iter()
            .filter(|frame| matches!(frame, ShellFrame::FilesDropped { .. }))
            .collect()
    }

    #[test]
    fn a_drop_reaches_a_pane_page_with_its_point_and_never_a_browser_site() {
        let paths = vec![PathBuf::from("/tmp/a b.rs"), PathBuf::from("/tmp/c.rs")];
        let to_the_page = ShellFrame::FilesDropped {
            paths: vec!["/tmp/a b.rs".into(), "/tmp/c.rs".into()],
            x: 12.5,
            y: 40.0,
        };
        let to_the_shell = HostEvent::FilesDropped {
            pane: PaneId::new("b1").unwrap(),
            paths,
        };
        let cases = [
            ("p1", (Vec::new(), vec![to_the_page])),
            ("b1", (vec![to_the_shell], Vec::new())),
        ];
        for (pane, expected) in cases {
            let mut f = shown(pane);
            let events = drop_on(&mut f, pane);
            assert_eq!((events, handed(&f)), expected, "{pane}");
        }
    }

    #[test]
    fn the_handler_reports_drops_and_passes_every_other_event_on() {
        let pane = PaneId::new("p1").unwrap();
        let owner = Owner::default();
        owner.assign(pane.clone());
        let (sink, inbox) = async_channel::unbounded();
        let inner: PageHandler = Arc::new(|event| event != PageEvent::Title("veto".into()));
        let handler = drop_handler(Some(inner), owner, (sink, None));
        let answers = (handler(dropped()), handler(PageEvent::Title("veto".into())));
        let paths = vec![PathBuf::from("/tmp/a b.rs"), PathBuf::from("/tmp/c.rs")];
        let report = HostReport::FilesDropped {
            paths,
            x: 12.5,
            y: 40.0,
        };
        assert_eq!(
            (answers, inbox.try_recv().ok()),
            ((true, false), Some(Inbound::host(pane, report)))
        );
    }
}
