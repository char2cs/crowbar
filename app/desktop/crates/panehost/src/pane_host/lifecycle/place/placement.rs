use layout::Layout;
use protocol::{PaneId, RelayScope};
use webview::{ParentWindow, Placement};

use crate::catalog::PaneKind;
use crate::catalog::PaneType;
use crate::catalog::install::entry_url::{entry_url, tagged};
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::lifecycle::phase::stage::Stage;
use crate::pane_host::reconcile::focus::key_holder::KeyHolder;
use crate::pane_host::reconcile::{PaneWindow, VisiblePane};
use crate::pane_host::slot::Id;
use crate::pane_host::slot::{BLANK_URL, Request};
use crate::pane_host::slot::{first_url, is_browser};
use crate::scheme::Assignment;

impl PaneHost {
    pub(crate) fn release_slot(
        &mut self,
        pane: &PaneId,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        let Some(slot_id) = runtime.slot else {
            return Ok(());
        };
        runtime.detach();
        let Some(slot) = self.pool.get(slot_id) else {
            return Ok(());
        };
        let (view, parent) = (slot.handle.id(), slot.parent);
        let handed = self.hand_back_keys(slot_id, (view, parent));
        self.revoke_relay(view);
        self.origins.remove(view);
        self.dropped.revoke(pane);
        self.pool.remove(slot_id);
        handed
    }

    pub(crate) fn hand_back_keys(
        &mut self,
        slot: Id,
        (view, parent): (webview::Id, ParentWindow),
    ) -> Result<()> {
        if self.handed != Some(KeyHolder::Page(view)) {
            return Ok(());
        }
        self.handed = Some(KeyHolder::Window(parent));
        let slot = self.pool.get(slot);
        Ok(slot.map_or(Ok(()), |slot| slot.handle.focus_parent())?)
    }

    pub(crate) fn revoke_relay(
        &self,
        view: webview::Id,
    ) {
        let Some(assignment) = self.origins.get(view) else {
            return;
        };
        let scope = RelayScope::new(assignment.host, assignment.pane, assignment.origin);
        self.transport.revoke_pane(&scope);
    }

    pub(crate) fn show(
        &mut self,
        window: &PaneWindow,
        visible: &VisiblePane,
        layout: &Layout,
    ) -> Result<()> {
        let stamp = self.stamp_shown();
        let Some(runtime) = self.panes.get(&visible.pane) else {
            return Ok(());
        };
        let Some(pane_type) = self.registry.get(&runtime.type_id).cloned() else {
            return self.release_slot(&visible.pane);
        };
        if runtime.kind == PaneKind::Native {
            return self.release_slot(&visible.pane);
        }
        if runtime.slot.is_none() && self.page_url(&pane_type, (visible, layout)) == BLANK_URL {
            return Ok(());
        }
        self.put_view(window.parent, (&pane_type, visible, layout))?;
        let Some(runtime) = self.panes.get_mut(&visible.pane) else {
            return Ok(());
        };
        runtime.reveal();
        runtime.last_shown = stamp;
        let overlays = &window.overlays;
        let spared = overlays.spares(Some(&visible.pane));
        let cut = overlays.cut_for(&visible.bounds).filter(|_| !spared);
        let before = runtime.header();
        runtime.shown_at = Some(visible.clone());
        runtime.hole = cut;
        if let Some(slot) = runtime.slot.and_then(|slot| self.pool.get(slot)) {
            slot.handle.set_cutout(cut)?;
            slot.handle.set_corners(visible.corners)?;
        }
        let followed = self.follow_cover(visible, overlays);
        let told = self.tell_header(&visible.pane, before);
        let height = self.tell_height(&visible.pane, 0.0);
        self.refresh_native_visibility(&visible.pane)
            .and(followed)
            .and(told)
            .and(height)
    }

    fn put_view(
        &mut self,
        parent: ParentWindow,
        (pane_type, visible, layout): (&PaneType, &VisiblePane, &Layout),
    ) -> Result<()> {
        let held = self.panes.get(&visible.pane);
        let Some(slot) = held.and_then(|runtime| runtime.slot) else {
            return self.load_or_take(parent, pane_type, (visible, layout));
        };
        self.move_view(&visible.pane, parent)?;
        self.place_slot(slot, self.placement_of(visible))
    }

    fn load_or_take(
        &mut self,
        parent: ParentWindow,
        pane_type: &PaneType,
        (visible, layout): (&VisiblePane, &Layout),
    ) -> Result<()> {
        let Some(ready) = self.ready_for(&pane_type.id) else {
            return self.assign_slot(parent, pane_type, (visible, layout));
        };
        self.hand_over(&ready, &visible.pane)?;
        self.panes.remove(&ready);
        self.move_view(&visible.pane, parent)?;
        let slot = self.panes.get(&visible.pane).and_then(|held| held.slot);
        slot.map_or(Ok(()), |slot| {
            self.place_slot(slot, self.placement_of(visible))
        })
    }

    fn page_url(
        &self,
        pane_type: &PaneType,
        (visible, layout): (&VisiblePane, &Layout),
    ) -> String {
        if is_browser(&pane_type.id) {
            return first_url(layout.pane(&visible.pane).map(|instance| &instance.state));
        }
        entry_url(&self.config.scheme, self.host_of(pane_type), pane_type)
    }

    fn web_view_kind(
        &self,
        pane_type: &PaneType,
    ) -> webview::Kind {
        if is_browser(&pane_type.id) {
            return webview::Kind::Browser;
        }
        match pane_type.id.extension() {
            Some(extension) => webview::Kind::Extension {
                install: self
                    .installs
                    .of(&(self.host_of(pane_type).clone(), extension.clone())),
                scheme: self.config.scheme.clone(),
                host: self.host_of(pane_type).clone(),
                extension,
            },
            None => webview::Kind::Core,
        }
    }

    pub(crate) fn assign_slot(
        &mut self,
        parent: ParentWindow,
        pane_type: &PaneType,
        (visible, layout): (&VisiblePane, &Layout),
    ) -> Result<()> {
        let browser = is_browser(&pane_type.id);
        let kind = self.web_view_kind(pane_type);
        let request = Request {
            parent,
            kind,
            placement: visible.placement(),
            background: self.looks.of(parent).behind(pane_type.surface),
        };
        let slot_id = self.new_slot(request)?;
        let Some(slot) = self.pool.get(slot_id) else {
            return Ok(());
        };
        let generation = slot.owner.assign(visible.pane.clone());
        if let Some(runtime) = self.panes.get_mut(&visible.pane) {
            runtime.slot = Some(slot_id);
            runtime.phase = PanePhase::Loading;
            runtime.stage = Stage::Hidden;
            runtime.surface = pane_type.surface;
        }
        let Some(slot) = self.pool.get(slot_id) else {
            return Ok(());
        };
        if browser {
            let url = self.page_url(pane_type, (visible, layout));
            let zoom = self.page_zoom().map(|factor| slot.handle.zoom(factor));
            zoom.transpose()?;
            return Ok(slot.handle.navigate(&url)?);
        }
        let url = self.address_of(pane_type, generation);
        let origin = pane_type.id.origin().clone();
        let assignment = Assignment {
            pane: visible.pane.clone(),
            origin,
            host: self.host_of(pane_type).clone(),
        };
        self.origins.set(slot.handle.id(), assignment);
        Ok(slot.handle.navigate(&url)?)
    }

    pub(super) fn address_of(
        &self,
        pane_type: &PaneType,
        generation: u64,
    ) -> String {
        let url = entry_url(&self.config.scheme, self.host_of(pane_type), pane_type);
        tagged(&url, &pane_type.id, generation)
    }

    pub(crate) fn new_slot(
        &mut self,
        request: Request,
    ) -> Result<Id> {
        let placement = request.placement;
        let born = Placement::whole(placement.clip);
        let slot = self.factory.create(request)?;
        let slot_id = self.pool.insert(slot);
        if born != placement {
            self.place_slot(slot_id, placement)?;
        }
        Ok(slot_id)
    }

    fn place_slot(
        &self,
        id: Id,
        placement: Placement,
    ) -> Result<()> {
        let slot = self.pool.get(id);
        Ok(slot.map_or(Ok(()), |slot| slot.handle.place(placement))?)
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;
    use webview::{Bounds, Call, Corners};

    use super::*;
    use crate::pane_host::LayoutSnapshot;
    use crate::test_support::{Fixture, WINDOW, bounds, fixture, instance, register};

    const CASES: [&str; 2] = ["a new view", "the view it has"];

    fn placements(f: &Fixture) -> Vec<Placement> {
        let calls = f.mock.calls().into_iter();
        let placed = calls.filter_map(|call| match call {
            Call::Place { placement, .. } => Some(placement),
            _ => None,
        });
        placed.collect()
    }

    #[test]
    fn a_placed_page_is_offset_inside_its_clip() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &[], None);
        let clip = Bounds {
            width: 120.0,
            ..bounds()
        };
        let shown = VisiblePane {
            page: bounds(),
            opacity: 0.5,
            ..VisiblePane::whole(PaneId::new("p1").unwrap(), clip, Corners::default())
        };
        let want = Placement {
            page: bounds(),
            clip,
            opacity: 0.5,
        };
        for pass in CASES {
            let main = PaneWindow::new(WINDOW, vec![shown.clone()]);
            let snapshot = LayoutSnapshot::from_layout(&f.layout, main);
            assert!(f.host.sync(&snapshot).failure.is_none(), "{pass}");
            assert_eq!(placements(&f).last(), Some(&want), "{pass}");
        }
    }

    const LEAVINGS: [(&str, usize); 2] = [("its tab is closed", 1), ("it is parked", 0)];

    fn views_navigated(f: &Fixture) -> Vec<webview::Id> {
        let calls = f.mock.calls().into_iter();
        let navigated = calls.filter_map(|call| match call {
            Call::Navigate { id, .. } => Some(id),
            _ => None,
        });
        navigated.collect()
    }

    fn assert_the_next_pane_gets_a_view_of_its_own((case, closed): (&str, usize)) {
        let mut f = fixture();
        let panes = [instance("a", "core.chat"), instance("b", "core.chat")];
        f.sync(&panes, &["a"], Some("a"));
        register(&mut f, "a", "core.chat");
        let first = f.mock.live_views();
        let before = f.mock.calls().len();
        f.sync(&panes[closed..], &["b"], Some("b"));
        let after = f.mock.calls().split_off(before);
        let keys = after
            .iter()
            .position(|call| matches!(call, Call::FocusParent { id } if *id == first[0]));
        let gone = after
            .iter()
            .position(|call| matches!(call, Call::Destroy { id } if *id == first[0]));
        assert!(keys.is_some() && keys < gone, "{case}: {after:?}");
        let navigated = views_navigated(&f);
        assert_eq!(navigated.len(), 2, "{case}: one page each");
        assert_ne!(navigated[0], navigated[1], "{case}: never a second page");
        assert_eq!(f.mock.live_views(), navigated[1..], "{case}");
        let revoked = PaneId::new("a").unwrap();
        assert_eq!(f.revoked.panes(), [revoked], "{case}: relay revoked");
    }

    #[test]
    fn a_web_view_goes_with_its_page_and_never_loads_another() {
        LEAVINGS
            .into_iter()
            .for_each(assert_the_next_pane_gets_a_view_of_its_own);
    }

    #[test]
    fn an_extension_view_is_locked_to_the_folder_of_the_page_it_is_sent_to() {
        let mut f = fixture();
        f.sync(&[instance("r", "ext.git.review")], &["r"], Some("r"));
        let calls = f.mock.calls();
        let bundle = calls.iter().find_map(|call| match call {
            Call::Create { kind, .. } => kind.bundle(),
            _ => None,
        });
        let page = calls.iter().find_map(|call| match call {
            Call::Navigate { url, .. } => Some(url.clone()),
            _ => None,
        });
        let (bundle, page) = (bundle.unwrap(), page.unwrap());
        assert_eq!(bundle, "crowbar://local/panes/ext/git/");
        assert!(page.starts_with(&bundle), "{page}");
    }

    #[test]
    fn releasing_a_pane_without_a_view_does_nothing() {
        let mut f = fixture();
        f.host
            .release_slot(&PaneId::new("missing").unwrap())
            .unwrap();
        assert_eq!(f.host.web_view_count(), 0, "no view");
        assert!(f.revoked.panes().is_empty(), "nothing revoked");
    }
}
