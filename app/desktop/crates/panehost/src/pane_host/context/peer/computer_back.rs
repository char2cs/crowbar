use protocol::{EventName, HostId, PaneId, ShellFrame};
use serde_json::Value;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::reconcile::Failures;

const BACK: &str = "computer.back";

impl PaneHost {
    pub fn computer_back(
        &mut self,
        host: &HostId,
    ) -> Result<()> {
        let back = EventName::new(BACK)?;
        let mut failures = Failures::default();
        for pane in self.pages_from(host) {
            failures.note(self.take_up(&pane, &back));
        }
        failures.into_first().map_or(Ok(()), Err)
    }

    fn pages_from(
        &self,
        host: &HostId,
    ) -> Vec<PaneId> {
        let is_from = |pane: &PaneId| {
            let kind = self.slot_of(pane).map(|slot| &slot.kind);
            matches!(kind, Ok(webview::Kind::Extension { host: of, .. }) if of == host)
        };
        let pages = self.panes.keys().filter(|pane| is_from(pane));
        pages.cloned().collect()
    }

    fn take_up(
        &mut self,
        pane: &PaneId,
        back: &EventName,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get(pane) else {
            return Ok(());
        };
        if runtime.phase == PanePhase::Loading {
            return self.release_slot(pane);
        }
        let Some(extension_id) = runtime.type_id.extension().filter(|_| runtime.awaits(back))
        else {
            return Ok(());
        };
        let told = ShellFrame::ExtensionEvent {
            extension_id,
            space_id: None,
            name: back.clone(),
            payload: Value::Null,
        };
        self.send(pane, &told)
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneFrame, RequestId};
    use webview::Call;

    use super::*;
    use crate::test_support::{Fixture, fixture, frames_sent, instance, register};

    const REVIEW: &str = "ext.git.review";

    fn show(f: &mut Fixture) {
        f.sync(&[instance("r", REVIEW)], &["r"], Some("r"));
    }

    fn come_back(
        f: &mut Fixture,
        host: &str,
    ) {
        let host = HostId::new(host).unwrap();
        f.host.computer_back(&host).unwrap();
        show(f);
    }

    fn loads(f: &Fixture) -> usize {
        let calls = f.mock.calls();
        let loads = calls.iter().filter(
            |call| matches!(call, Call::Navigate { url, .. } if url.contains("/panes/ext/git/")),
        );
        loads.count()
    }

    fn told(f: &Fixture) -> usize {
        let frames = frames_sent(&f.mock).into_iter();
        let is_back = |frame: &ShellFrame| matches!(frame, ShellFrame::ExtensionEvent { name, .. } if name.as_str() == BACK);
        frames.filter(is_back).count()
    }

    #[test]
    fn a_page_that_never_came_up_is_loaded_again_when_its_own_computer_is_back() {
        let mut f = fixture();
        show(&mut f);
        assert_eq!(loads(&f), 1);
        come_back(&mut f, "build-box");
        assert_eq!(loads(&f), 1, "another computer");
        come_back(&mut f, "local");
        assert_eq!(loads(&f), 2);
    }

    #[test]
    fn a_page_that_asked_before_it_registered_hears_it_too() {
        let mut f = fixture();
        show(&mut f);
        let follow = PaneFrame::Subscribe {
            id: RequestId::new(1),
            event: EventName::new(BACK).unwrap(),
        };
        f.post("r", &protocol::encode(&follow).unwrap());
        register(&mut f, "r", REVIEW);
        come_back(&mut f, "local");
        assert_eq!((loads(&f), told(&f)), (1, 1));
    }

    #[test]
    fn a_page_that_is_there_stays_and_hears_it_when_it_asked_to() {
        let mut f = fixture();
        show(&mut f);
        register(&mut f, "r", REVIEW);
        come_back(&mut f, "local");
        assert_eq!((loads(&f), told(&f)), (1, 0), "it did not ask");
        let follow = PaneFrame::Subscribe {
            id: RequestId::new(1),
            event: EventName::new(BACK).unwrap(),
        };
        f.post("r", &protocol::encode(&follow).unwrap());
        come_back(&mut f, "build-box");
        assert_eq!(told(&f), 0, "another computer");
        come_back(&mut f, "local");
        assert_eq!((loads(&f), told(&f)), (1, 1));
    }
}
