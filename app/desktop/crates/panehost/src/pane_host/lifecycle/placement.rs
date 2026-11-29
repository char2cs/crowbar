use layout::Layout;
use protocol::{PaneId, RelayScope};
use webview::{ParentWindow, Placement, Visibility};

use crate::catalog::PaneKind;
use crate::catalog::PaneType;
use crate::catalog::{entry_url, tagged};
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_phase::PanePhase;
use crate::pane_host::lifecycle::stage::Stage;
use crate::pane_host::reconcile::{Overlays, VisiblePane};
use crate::slot::Id;
use crate::slot::{BLANK_URL, Request};
use crate::slot::{first_url, is_browser};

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
        let view = slot.handle.id();
        let driven = slot
            .handle
            .set_visibility(Visibility::Hidden)
            .and_then(|()| slot.handle.navigate(BLANK_URL));
        self.revoke_relay(view);
        self.origins.remove(view);
        match driven {
            Ok(()) => self.pool.release(slot_id),
            Err(ref error) => {
                tracing::warn!(%error, "slot could not be parked, discarding it");
                self.pool.discard(slot_id);
            },
        }
        Ok(driven?)
    }

    fn revoke_relay(
        &self,
        view: webview::Id,
    ) {
        let Some(assignment) = self.origins.get(view) else {
            return;
        };
        let scope = RelayScope::new(self.config.host.clone(), assignment.pane, assignment.origin);
        self.transport.revoke_pane(&scope);
    }

    pub(crate) fn show(
        &mut self,
        parent: ParentWindow,
        visible: &VisiblePane,
        (layout, overlays): (&Layout, &Overlays),
    ) -> Result<()> {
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
        match runtime.slot {
            Some(slot) => self.place_slot(slot, visible.placement())?,
            None => self.assign_slot(parent, &pane_type, (visible, layout))?,
        }
        let Some(runtime) = self.panes.get_mut(&visible.pane) else {
            return Ok(());
        };
        runtime.reveal();
        let spared = overlays.spares(Some(&visible.pane));
        runtime.covered = !spared && overlays.covered.hides(&visible.bounds);
        let cut = overlays.cut_for(&visible.bounds).filter(|_| !spared);
        if let Some(slot) = runtime.slot.and_then(|slot| self.pool.get(slot)) {
            slot.handle.set_cutout(cut)?;
            slot.handle.set_corners(visible.corners)?;
        }
        self.refresh_native_visibility(&visible.pane)
    }

    fn page_url(
        &self,
        pane_type: &PaneType,
        (visible, layout): (&VisiblePane, &Layout),
    ) -> String {
        if is_browser(&pane_type.id) {
            return first_url(layout.pane(&visible.pane).map(|instance| &instance.state));
        }
        entry_url(&self.config.scheme, &self.config.host, pane_type)
    }

    pub(crate) fn assign_slot(
        &mut self,
        parent: ParentWindow,
        pane_type: &PaneType,
        (visible, layout): (&VisiblePane, &Layout),
    ) -> Result<()> {
        let browser = is_browser(&pane_type.id);
        let kind = match pane_type.id.extension() {
            _ if browser => webview::Kind::Browser,
            Some(extension) => webview::Kind::Extension(extension),
            None => webview::Kind::Core,
        };
        let url = self.page_url(pane_type, (visible, layout));
        let request = Request {
            parent,
            kind,
            placement: visible.placement(),
        };
        let slot_id = self.take_slot(request)?;
        let Some(slot) = self.pool.get(slot_id) else {
            return Ok(());
        };
        let generation = slot.owner.assign(visible.pane.clone());
        if let Some(runtime) = self.panes.get_mut(&visible.pane) {
            runtime.slot = Some(slot_id);
            runtime.phase = PanePhase::Loading;
            runtime.stage = Stage::Hidden;
        }
        let Some(slot) = self.pool.get(slot_id) else {
            return Ok(());
        };
        if browser {
            return Ok(slot.handle.navigate(&url)?);
        }
        let origin = pane_type.id.origin().clone();
        self.origins
            .set(slot.handle.id(), visible.pane.clone(), origin);
        Ok(slot.handle.navigate(&tagged(&url, generation))?)
    }

    pub(crate) fn take_slot(
        &mut self,
        request: Request,
    ) -> Result<Id> {
        let placement = request.placement;
        if let Some(free) = self.pool.find_free(&request.kind) {
            self.place_slot(free, placement)?;
            return Ok(free);
        }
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
    use crate::test_support::{Fixture, bounds, fixture, instance};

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
            let visible = vec![shown.clone()];
            let snapshot = LayoutSnapshot::from_layout(&f.layout, ParentWindow::X11(1), visible);
            assert!(f.host.sync(&snapshot).failure.is_none(), "{pass}");
            assert_eq!(placements(&f).last(), Some(&want), "{pass}");
        }
    }

    #[test]
    fn releasing_a_shown_pane_keeps_an_idle_core_view_and_revokes_its_relay() {
        let mut f = fixture();
        let pane = PaneId::new("p1").unwrap();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        f.host.release_slot(&pane).unwrap();
        assert_eq!(f.host.web_view_count(), 1, "idle view kept for reuse");
        assert_eq!(f.revoked.panes(), [pane], "relay revoked");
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
