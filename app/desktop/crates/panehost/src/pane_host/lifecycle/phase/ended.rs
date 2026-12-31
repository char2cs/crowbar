use protocol::PaneId;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::keeps::Keeps;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;

impl PaneHost {
    pub(crate) fn page_ended(
        &mut self,
        pane: &PaneId,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        if runtime.keeps == Keeps::AnEmptyPage {
            let released = self.release_slot(pane);
            self.panes.remove(pane);
            return released;
        }
        if runtime.is_mounted() {
            runtime.phase = PanePhase::Loading;
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneTypeId;
    use webview::PageEvent;

    use super::*;
    use crate::test_support::{Fixture, fixture, instance, register};

    const CHAT: &str = "core.chat";
    type Case = (&'static str, fn(&mut Fixture, &str));

    const CASES: [Case; 2] = [
        ("while it loads", |_, _| {}),
        ("while it waits", |f, page| drop(register(f, page, CHAT))),
    ];

    fn show(
        f: &mut Fixture,
        id: &str,
    ) {
        let panes = ["t1", "t2"].map(|id| instance(id, CHAT));
        f.sync(&panes, &[id], Some(id));
    }

    fn opened() -> Fixture {
        let mut f = fixture();
        f.host.keep_ready(PaneTypeId::new(CHAT).unwrap());
        show(&mut f, "t1");
        register(&mut f, "t1", CHAT);
        f
    }

    fn ready(f: &Fixture) -> Option<String> {
        let mut panes = f.host.panes.iter();
        let ready = panes.find(|(_, runtime)| runtime.keeps == Keeps::AnEmptyPage);
        ready.map(|(id, _)| id.as_str().to_owned())
    }

    fn end(
        f: &mut Fixture,
        view: webview::Id,
    ) {
        f.mock.simulate_page(view, PageEvent::Ended).unwrap();
        assert_eq!(f.delivered(), []);
    }

    fn assert_a_new_page_waits_after((case, before): Case) {
        let mut f = opened();
        let page = ready(&f).unwrap();
        before(&mut f, &page);
        let view = f.view_of(&page);
        end(&mut f, view);
        assert_eq!((ready(&f), f.host.web_view_count()), (None, 1), "{case}");
        show(&mut f, "t1");
        let next = ready(&f).expect(case);
        assert_ne!(f.view_of(&next), view, "{case}");
    }

    #[test]
    fn a_ready_page_that_ends_gives_its_place_back_and_a_new_one_is_made() {
        CASES.into_iter().for_each(assert_a_new_page_waits_after);
    }

    #[test]
    fn a_thread_whose_page_ended_is_mounted_again_once_the_page_is_back() {
        let mut f = opened();
        let pane = PaneId::new("t1").unwrap();
        let view = f.view_of("t1");
        end(&mut f, view);
        assert!(!f.host.is_mounted(&pane));
        f.load_again("t1", CHAT);
        assert!(f.host.is_mounted(&pane));
        assert_eq!(f.view_of("t1"), view);
    }

    #[test]
    fn an_ended_page_is_not_kept_for_the_next_thread() {
        let mut f = opened();
        let view = f.view_of("t1");
        end(&mut f, view);
        show(&mut f, "t2");
        assert!(!f.mock.live_views().contains(&view));
    }
}
