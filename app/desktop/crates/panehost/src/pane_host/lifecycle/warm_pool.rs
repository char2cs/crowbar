use std::collections::HashMap;

use layout::Layout;
use protocol::{Lifecycle, PaneId};

use crate::catalog::PaneLifecycle;
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::surface::Surface;

const WARM_PER_SURFACE: usize = 2;

impl PaneHost {
    pub(crate) fn stamp_shown(&mut self) -> u64 {
        self.shown_clock += 1;
        self.shown_clock
    }

    pub(crate) fn is_warm(
        &self,
        runtime: &PaneRuntime,
    ) -> bool {
        runtime.type_id.extension().is_some()
            && self.lifecycle_of(&runtime.type_id) == PaneLifecycle::Parkable
    }

    pub(crate) fn keep_warm(
        &mut self,
        pane: &PaneId,
        layout: &Layout,
    ) -> Result<()> {
        self.hide_in_place(pane, layout)
    }

    pub(crate) fn trim_warm_pool(
        &mut self,
        layout: &Layout,
    ) -> Result<()> {
        let mut warm: Vec<(Surface, u64, PaneId)> = self
            .panes
            .iter()
            .filter(|(_, runtime)| self.is_hidden_warm(runtime))
            .map(|(id, runtime)| (runtime.surface, runtime.last_shown, id.clone()))
            .collect();
        warm.sort();
        let mut kept: HashMap<Surface, usize> = HashMap::new();
        let mut outcome = Ok(());
        for (surface, _, pane) in warm.into_iter().rev() {
            let count = kept.entry(surface).or_default();
            *count += 1;
            let over = *count > WARM_PER_SURFACE;
            let sent = over.then(|| self.send_lifecycle(&pane, Lifecycle::Destroy, layout));
            let released = over.then(|| self.release_slot(&pane));
            outcome = outcome
                .and(sent.unwrap_or(Ok(())))
                .and(released.unwrap_or(Ok(())));
        }
        outcome
    }

    fn is_hidden_warm(
        &self,
        runtime: &PaneRuntime,
    ) -> bool {
        runtime.slot.is_some() && !runtime.is_visible() && self.is_warm(runtime)
    }
}

#[cfg(test)]
mod tests {
    use protocol::Lifecycle;

    use super::Surface;
    use crate::catalog::PaneLifecycle;
    use crate::test_support::{Fixture, fixture, instance, lifecycle_events, pane_type, register};

    const PAGES: [&str; 4] = ["r1", "r2", "r3", "r4"];
    const SURFACES: [Surface; 2] = [Surface::IdeTabs, Surface::Standalone];
    const MIXED: [&str; 6] = ["t1", "t2", "t3", "t4", "c1", "c2"];
    const REVIEW: &str = "ext.git.review";

    fn show(
        f: &mut Fixture,
        id: &str,
    ) {
        let panes = PAGES.map(|id| instance(id, "ext.git.review"));
        f.sync(&panes, &[id], Some(id));
        register(f, id, "ext.git.review");
    }

    fn show_first(
        f: &mut Fixture,
        count: usize,
    ) {
        for id in &PAGES[..count] {
            show(f, id);
        }
    }

    fn loaded(
        f: &Fixture,
        id: &str,
    ) -> bool {
        let pane = protocol::PaneId::new(id).unwrap();
        f.host.panes.get(&pane).is_some_and(|r| r.slot.is_some())
    }

    fn touch(
        f: &mut Fixture,
        ids: &[&str],
    ) {
        for id in ids {
            let pane = protocol::PaneId::new(*id).unwrap();
            let stamp = f.host.stamp_shown();
            f.host.panes.get_mut(&pane).unwrap().last_shown = stamp;
        }
    }

    fn destroys(f: &Fixture) -> usize {
        let events = lifecycle_events(&f.mock);
        events.iter().filter(|e| **e == Lifecycle::Destroy).count()
    }

    type Case = (&'static str, &'static [&'static str], [bool; 4], usize);

    const CASES: &[Case] = &[
        (
            "the first shown goes first",
            &[],
            [false, true, true, true],
            1,
        ),
        (
            "a page shown again since goes last",
            &["r1"],
            [true, false, true, true],
            1,
        ),
    ];

    #[test]
    fn a_third_hidden_extension_page_evicts_the_least_recently_shown() {
        for (name, restamped, expected, destroyed) in CASES {
            let mut f = fixture();
            show_first(&mut f, 3);
            assert_eq!(f.host.web_view_count(), 3, "{name}: two warm, one shown");
            assert_eq!(destroys(&f), 0, "{name}: nothing evicted yet");
            touch(&mut f, restamped);
            show(&mut f, "r4");
            assert_eq!(PAGES.map(|id| loaded(&f, id)), *expected, "{name}");
            assert_eq!(destroys(&f), *destroyed, "{name}: destroy frames");
            assert_eq!(f.host.web_view_count(), 3, "{name}: released");
        }
    }

    #[test]
    fn a_page_shown_again_through_sync_outlives_the_others() {
        let mut f = fixture();
        show_first(&mut f, 3);
        show(&mut f, "r1");
        show(&mut f, "r4");
        assert_eq!(PAGES.map(|id| loaded(&f, id)), [true, false, true, true]);
        assert_eq!(destroys(&f), 1, "destroy frames");
    }

    fn show_among(
        f: &mut Fixture,
        id: &str,
    ) {
        let panes = MIXED.map(|id| instance(id, REVIEW));
        f.sync(&panes, &[id], Some(id));
        register(f, id, REVIEW);
    }

    #[test]
    fn only_the_surface_over_its_cap_loses_its_least_recently_shown() {
        let mut f = fixture();
        for id in ["t1", "t2", "c1", "c2"] {
            show_among(&mut f, id);
            let pane = protocol::PaneId::new(id).unwrap();
            let runtime = f.host.panes.get_mut(&pane).unwrap();
            runtime.surface = SURFACES[usize::from(id.starts_with('c'))];
        }
        show_among(&mut f, "t3");
        assert_eq!(destroys(&f), 0, "two hidden on each surface");
        show_among(&mut f, "t4");
        let kept = MIXED.map(|id| loaded(&f, id));
        assert_eq!(kept, [false, true, true, true, true, true]);
        assert_eq!(destroys(&f), 1, "destroy frames");
    }

    #[test]
    fn core_panes_are_never_pooled() {
        let mut f = fixture();
        let panes = ["c1", "c2", "c3", "c4"];
        let instances = panes.map(|id| instance(id, "core.chat"));
        for id in panes {
            f.sync(&instances, &[id], Some(id));
            register(&mut f, id, "core.chat");
        }
        assert_eq!(f.host.web_view_count(), 1, "parked as before");
    }

    #[test]
    fn a_destroy_on_hide_extension_pane_is_not_kept_warm() {
        let mut f = fixture();
        let scratch = pane_type("ext.git.scratch", PaneLifecycle::DestroyOnHide);
        f.host.registry_mut().register(scratch).unwrap();
        let panes = [instance("s1", "ext.git.scratch")];
        f.sync(&panes, &["s1"], Some("s1"));
        register(&mut f, "s1", "ext.git.scratch");
        f.sync(&panes, &[], None);
        assert_eq!(f.host.web_view_count(), 0, "destroyed");
    }
}
