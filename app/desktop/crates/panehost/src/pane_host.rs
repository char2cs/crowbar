mod context;
mod lifecycle;
mod page;
mod panel;
mod reconcile;
pub(crate) mod slot;

pub use page::browser::BrowseAction;
pub use page::ipc::extension_event::ExtensionEvent;
pub use page::picture::{FrozenPage, PageNotice, Ticket};
pub use panel::modal_page::ModalPage;
pub use panel::sidebar_panel::SidebarPanel;
pub use reconcile::{
    Covered, Keyboard, LayoutSnapshot, Overlays, PaneDisplay, PaneKinds, PaneWindow, SyncReport,
    VisiblePane, WindowLook,
};

use std::collections::{BTreeMap, BTreeSet};
use std::sync::Arc;

use protocol::{
    DaemonTransport, HostId, KeyBinding, PaneId, PaneTypeId, SettingValues, ShellFrame, encode,
};
use webview::ParentWindow;

use crate::catalog::{ExtensionViews, IdeTabs, Installs, PaneKind, PaneRegistry};
use crate::error::Result;
use crate::pane_host::context::around::shell_around::ShellAround;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::page::picture::pictures::Pictures;
use crate::pane_host::reconcile::focus::key_holder::KeyHolder;
use crate::pane_host::reconcile::pane_window::looks::Looks;
use crate::pane_host::reconcile::report::failures::Failures;
use crate::pane_host::slot::{Config, Factory, Gate, Inbound, Pool};
use crate::scheme::{DroppedFiles, OriginTable, PaneMenus, PaneTables};

pub struct PaneHost {
    pub(crate) registry: PaneRegistry,
    pub(crate) factory: Factory,
    pub(crate) pool: Pool,
    pub(crate) origins: OriginTable,
    pub(crate) menus: PaneMenus,
    pub(crate) installs: Installs,
    pub(crate) ide_tabs: IdeTabs,
    pub(crate) ide_tab_types: BTreeSet<PaneTypeId>,
    pub(crate) views: ExtensionViews,
    pub(crate) view_types: BTreeSet<PaneTypeId>,
    pub(crate) dropped: DroppedFiles,
    pub(crate) transport: Arc<dyn DaemonTransport>,
    pub(crate) panes: BTreeMap<PaneId, PaneRuntime>,
    pub(crate) panels: BTreeMap<PaneId, layout::PaneInstance>,
    pub(crate) read_only: BTreeSet<PaneId>,
    pub(crate) keybindings: Vec<KeyBinding>,
    pub(crate) looks: Looks,
    pub(crate) key: Option<ParentWindow>,
    pub(crate) chat_zoom: Option<u16>,
    pub(crate) around: ShellAround,
    pub(crate) settings: Option<SettingValues>,
    pub(crate) paired_hosts: Option<Vec<protocol::PairedHost>>,
    pub(crate) held_chats: BTreeSet<String>,
    pub(crate) agents_revision: u64,
    pub(crate) shown_clock: u64,
    pub(crate) kept_ready: Option<PaneTypeId>,
    pub(crate) focused: Option<PaneId>,
    pub(crate) keyboard: Keyboard,
    pub(crate) handed: Option<KeyHolder>,
    pub(crate) inbox: async_channel::Receiver<Inbound>,
    pub(crate) gate: Arc<Gate>,
    pub(crate) pictures: Pictures,
    pub(crate) extension_host: HostId,
    pub(crate) config: Config,
}

impl std::fmt::Debug for PaneHost {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("PaneHost")
            .field("panes", &self.panes.len())
            .finish_non_exhaustive()
    }
}

impl PaneHost {
    #[must_use]
    pub fn new(
        config: Config,
        webviews: webview::Host,
        tables: PaneTables,
        transport: Arc<dyn DaemonTransport>,
    ) -> Self {
        let (sink, inbox) = async_channel::unbounded();
        let gate = Arc::new(Gate::new(sink));
        let dropped = tables.dropped.clone();
        Self {
            registry: PaneRegistry::default(),
            pool: Pool::default(),
            factory: Factory::new(webviews, config.clone(), Arc::clone(&gate), dropped),
            origins: tables.origins,
            menus: tables.menus,
            installs: tables.installs,
            ide_tabs: tables.ide_tabs,
            ide_tab_types: BTreeSet::new(),
            views: tables.views,
            view_types: BTreeSet::new(),
            dropped: tables.dropped,
            transport,
            panes: BTreeMap::new(),
            panels: BTreeMap::new(),
            read_only: BTreeSet::new(),
            keybindings: Vec::new(),
            looks: Looks::default(),
            key: None,
            chat_zoom: None,
            around: ShellAround::default(),
            settings: None,
            paired_hosts: None,
            held_chats: BTreeSet::new(),
            agents_revision: 0,
            shown_clock: 0,
            kept_ready: None,
            focused: None,
            keyboard: Keyboard::default(),
            handed: None,
            inbox,
            gate,
            pictures: Pictures::default(),
            extension_host: config.host.clone(),
            config,
        }
    }

    #[must_use]
    pub fn registry(&self) -> &PaneRegistry {
        &self.registry
    }

    pub fn registry_mut(&mut self) -> &mut PaneRegistry {
        &mut self.registry
    }

    #[must_use]
    pub fn inbox(&self) -> async_channel::Receiver<Inbound> {
        self.inbox.clone()
    }

    pub fn clear_browsing_data(&self) -> Result<()> {
        Ok(self.factory.clear_browsing_data()?)
    }

    #[must_use]
    pub fn web_view_count(&self) -> usize {
        self.pool.len()
    }

    #[must_use]
    pub fn display(
        &self,
        pane: &PaneId,
    ) -> PaneDisplay {
        let Some(runtime) = self.panes.get(pane) else {
            return PaneDisplay::Empty;
        };
        let type_id = &runtime.type_id;
        match &runtime.phase {
            _ if self.registry.get(type_id).is_none() => PaneDisplay::Placeholder {
                type_id: type_id.clone(),
            },
            _ if runtime.kind == PaneKind::Native => PaneDisplay::Native,
            PanePhase::Failed(message) | PanePhase::Withheld(message) => PaneDisplay::Error {
                message: message.clone(),
            },
            PanePhase::NeedsApproval(message) => PaneDisplay::NeedsApproval {
                message: message.clone(),
            },
            _ if runtime.slot.is_some() && runtime.is_visible() => PaneDisplay::Web,
            _ => PaneDisplay::Empty,
        }
    }

    pub fn sync(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
    ) -> SyncReport {
        let mut events = Vec::new();
        let mut failures = Failures::default();
        failures.note(self.tell_held_chats(snapshot.layout));
        failures.note(self.host_ide_tabs());
        failures.note(self.host_views());
        failures.note(self.host_panels(snapshot));
        failures.note(self.host_read_only(snapshot));
        failures.note(self.host_modals(snapshot.shown()));
        self.retire_removed(snapshot, &mut failures);
        let tracked: Vec<PaneId> = snapshot
            .pane_ids()
            .chain(self.panels.keys().cloned())
            .collect();
        for id in tracked {
            self.track((snapshot.layout, snapshot.kinds), &id);
        }
        self.hide_unlisted(snapshot, &mut events, &mut failures);
        failures.note(self.make_room_to_show(snapshot));
        self.show_windows(snapshot, &mut failures);
        failures.note(self.trim_warm_pool(snapshot.layout));
        failures.note(self.keep_one_ready(snapshot));
        self.focused.clone_from(&snapshot.focused);
        let held_by = std::mem::replace(&mut self.keyboard, snapshot.wanted_keyboard());
        self.mount_handed_over(snapshot.layout, &mut events, &mut failures);
        failures.note(self.route_activation(snapshot.layout));
        failures.note(self.settle_keyboard(&held_by));
        SyncReport {
            events,
            failure: failures.into_first(),
        }
    }

    pub fn send(
        &self,
        pane: &PaneId,
        frame: &ShellFrame,
    ) -> Result<()> {
        let slot = self.slot_of(pane)?;
        Ok(slot.handle.post_message(&encode(frame)?)?)
    }
}

#[cfg(test)]
mod tests {
    use protocol::{Lifecycle, PaneState};
    use serde_json::json;
    use webview::{Call, Visibility};

    use super::*;
    use crate::catalog::PaneLifecycle;
    use crate::error::Error;
    use crate::pane_host::page::browser::BrowseAction;
    use crate::pane_host::slot::HostEvent;
    use crate::test_support::*;

    fn is_mount(frame: &ShellFrame) -> bool {
        matches!(
            frame,
            ShellFrame::Lifecycle {
                event: Lifecycle::Mount,
                ..
            }
        )
    }

    fn a_visible_pane_gets_a_hidden_then_shown_web_view_at_its_entry_url() {
        let mut f = fixture();
        let chat = instance("p1", "core.chat");
        f.sync(&[chat], &["p1"], Some("p1"));
        let calls = f.mock.calls();
        assert!(
            matches!(&calls[0], Call::Create { url, kind: webview::Kind::Core, visibility: Visibility::Hidden, .. } if url == "about:blank"),
            "created blank and hidden: {calls:?}"
        );
        assert!(
            matches!(&calls[1], Call::Navigate { url, .. } if url == "crowbar://local/panes/core/x/index.html?g=1"),
            "then sent to its entry page: {calls:?}"
        );
        assert_eq!(shown(&f.mock), 1, "shown once placed");
        assert_eq!(
            f.host.display(&PaneId::new("p1").unwrap()),
            PaneDisplay::Web,
            "display"
        );
    }

    fn register_mounts_with_params_and_state_then_activates_the_focused_pane() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        assert!(
            lifecycle_events(&f.mock).is_empty(),
            "nothing is sent before the page registers"
        );
        register(&mut f, "p1", "core.chat");
        let frames = frames_sent(&f.mock);
        assert!(
            matches!(&frames[0], ShellFrame::Lifecycle { event: Lifecycle::Mount, params, state, .. }
            if params.get("threadId") == Some("p1") && state.as_value() == &json!({"from": "p1"})),
            "{frames:?}"
        );
        assert_eq!(
            lifecycle_events(&f.mock),
            [Lifecycle::Mount, Lifecycle::Activate],
            "mount then activate"
        );
    }

    fn focus_moves_activation_between_panes() {
        let mut f = fixture();
        let panes = [instance("p1", "core.chat"), instance("p2", "core.chat")];
        f.sync(&panes, &["p1", "p2"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        register(&mut f, "p2", "core.chat");
        f.sync(&panes, &["p1", "p2"], Some("p2"));
        let events = lifecycle_events(&f.mock);
        assert_eq!(
            events,
            [
                Lifecycle::Mount,
                Lifecycle::Activate,
                Lifecycle::Mount,
                Lifecycle::Deactivate,
                Lifecycle::Activate
            ],
            "p1 mounted+active, p2 mounted, then focus moved"
        );
    }

    fn clearing_browsing_data_is_forwarded_to_the_web_view_engine() {
        let f = fixture();
        assert!(f.host.clear_browsing_data().is_ok(), "accepted");
        assert_eq!(f.mock.calls(), [Call::ClearBrowsingData]);
    }

    fn a_parked_pane_is_restored_from_its_state() {
        let mut f = fixture();
        let panes = [instance("a", "core.chat"), instance("b", "core.chat")];
        f.sync(&panes, &["a"], Some("a"));
        register(&mut f, "a", "core.chat");
        f.sync(&panes, &["b"], Some("b"));
        register(&mut f, "b", "core.chat");
        f.sync(&panes, &["a"], Some("a"));
        register(&mut f, "a", "core.chat");
        let mounts: Vec<ShellFrame> = frames_sent(&f.mock).into_iter().filter(is_mount).collect();
        assert!(
            matches!(&mounts[2], ShellFrame::Lifecycle { pane_id, state, .. } if pane_id.as_str() == "a" && state.as_value() == &json!({"from": "a"})),
            "a restored from its state"
        );
    }

    fn releasing_a_pane_revokes_its_relay_tokens() {
        let mut f = fixture();
        let panes = [instance("p1", "core.chat")];
        f.sync(&panes, &["p1"], Some("p1"));
        assert!(
            f.revoked.panes().is_empty(),
            "shown panes keep their tokens"
        );
        f.sync(&panes, &[], None);
        assert_eq!(f.revoked.panes(), [PaneId::new("p1").unwrap()]);
    }

    fn destroy_on_hide_drops_state_and_remounts_empty() {
        let mut f = fixture();
        let panes = [instance("s", "core.scratch")];
        f.sync(&panes, &["s"], Some("s"));
        register(&mut f, "s", "core.scratch");
        let events = f.sync(&panes, &[], None);
        assert_eq!(
            events,
            [HostEvent::StateDiscarded {
                pane: PaneId::new("s").unwrap()
            }],
            "shell is told"
        );
        assert!(
            lifecycle_events(&f.mock).contains(&Lifecycle::Destroy),
            "destroy sent"
        );
        f.sync(&panes, &["s"], Some("s"));
        register(&mut f, "s", "core.scratch");
        let last_mount = frames_sent(&f.mock).into_iter().rev().find(is_mount);
        assert!(
            matches!(last_mount, Some(ShellFrame::Lifecycle { state, .. }) if state == PaneState::default()),
            "empty state"
        );
    }

    fn a_pane_of_an_unregistered_type_shows_a_placeholder_and_keeps_its_state() {
        let mut f = fixture();
        let orphan = instance("o", "ext.gone.thing");
        f.sync(std::slice::from_ref(&orphan), &["o"], Some("o"));
        assert!(f.mock.calls().is_empty(), "no web view for a missing type");
        assert_eq!(
            f.host.display(&orphan.pane_id),
            PaneDisplay::Placeholder {
                type_id: orphan.type_id.clone()
            },
            "placeholder"
        );
        f.sync(&[orphan], &[], None);
    }

    fn removing_a_pane_from_the_layout_destroys_it_and_frees_its_view() {
        let mut f = fixture();
        let panes = [instance("p1", "core.chat")];
        f.sync(&panes, &["p1"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        f.sync(&[], &[], None);
        assert!(
            lifecycle_events(&f.mock).contains(&Lifecycle::Destroy),
            "destroy sent"
        );
        assert_eq!(
            f.host.display(&PaneId::new("p1").unwrap()),
            PaneDisplay::Empty,
            "forgotten"
        );
    }

    fn send_to_a_pane_without_a_web_view_is_a_typed_error() {
        let f = fixture();
        let frame = ShellFrame::Keybindings {
            bindings: Vec::new(),
        };
        assert!(
            matches!(
                f.host.send(&PaneId::new("nope").unwrap(), &frame),
                Err(Error::NotShown(_))
            ),
            "no view"
        );
    }

    fn a_browser_pane_gets_no_origin_so_the_relay_never_authorises_it() {
        let mut f = fixture();
        f.host
            .registry_mut()
            .register(pane_type("core.browser", PaneLifecycle::Parkable))
            .unwrap();
        f.sync(
            &[browser_at("b1", "https://example.com/")],
            &["b1"],
            Some("b1"),
        );
        let calls = f.mock.calls();
        let Some(Call::Create { id, kind, .. }) = calls.first() else {
            panic!("no web view was created: {calls:?}");
        };
        assert_eq!(*kind, webview::Kind::Browser);
        assert!(f.host.origins.get(*id).is_none(), "{calls:?}");
    }

    fn only_a_browser_pane_with_a_web_view_can_be_browsed() {
        let mut f = fixture();
        f.host
            .registry_mut()
            .register(pane_type("core.browser", PaneLifecycle::Parkable))
            .unwrap();
        f.sync(
            &[
                browser_at("b1", "https://example.com/"),
                instance("c1", "core.chat"),
            ],
            &["b1", "c1"],
            Some("b1"),
        );
        let go = BrowseAction::Go(::browser::PageUrl::parse("https://example.com/").unwrap());
        assert!(f.host.browse(&PaneId::new("b1").unwrap(), &go).is_ok());
        assert!(
            f.host
                .browse(&PaneId::new("b1").unwrap(), &BrowseAction::Back)
                .is_ok()
        );
        assert!(matches!(
            f.host.browse(&PaneId::new("c1").unwrap(), &go),
            Err(Error::NotShown(_))
        ));
        let navigated = f.mock.calls().into_iter().any(
            |call| matches!(call, Call::Navigate { url, .. } if url == "https://example.com/"),
        );
        assert!(navigated);
    }

    fn zooms(f: &Fixture) -> Vec<f64> {
        let calls = f.mock.calls().into_iter();
        let factors = calls.filter_map(|call| match call {
            Call::Zoom { factor, .. } => Some(factor),
            _ => None,
        });
        factors.collect()
    }

    fn store_zoom(
        f: &mut Fixture,
        percent: Option<f64>,
    ) {
        let values = SettingValues::default();
        let values = match percent {
            Some(percent) => values.with("browserZoom", serde_json::json!(percent)),
            None => Ok(values),
        };
        f.host.set_settings(values.unwrap()).unwrap();
    }

    fn a_browser_pane_opens_at_the_page_zoom_setting() {
        let cases = [(None, vec![]), (Some(150.0), vec![1.5])];
        for (percent, expected) in cases {
            let mut f = fixture();
            f.host
                .registry_mut()
                .register(pane_type("core.browser", PaneLifecycle::Parkable))
                .unwrap();
            store_zoom(&mut f, percent);
            f.sync(
                &[browser_at("b1", "https://example.com/")],
                &["b1"],
                Some("b1"),
            );
            let zoomed = zooms(&f);
            assert_eq!(zoomed, expected, "{percent:?}");
        }
    }

    const CASES: &[fn()] = &[
        a_visible_pane_gets_a_hidden_then_shown_web_view_at_its_entry_url,
        register_mounts_with_params_and_state_then_activates_the_focused_pane,
        focus_moves_activation_between_panes,
        clearing_browsing_data_is_forwarded_to_the_web_view_engine,
        a_parked_pane_is_restored_from_its_state,
        releasing_a_pane_revokes_its_relay_tokens,
        destroy_on_hide_drops_state_and_remounts_empty,
        a_pane_of_an_unregistered_type_shows_a_placeholder_and_keeps_its_state,
        removing_a_pane_from_the_layout_destroys_it_and_frees_its_view,
        send_to_a_pane_without_a_web_view_is_a_typed_error,
        a_browser_pane_gets_no_origin_so_the_relay_never_authorises_it,
        only_a_browser_pane_with_a_web_view_can_be_browsed,
        a_browser_pane_opens_at_the_page_zoom_setting,
    ];

    #[test]
    fn the_host_drives_every_pane_through_its_lifecycle() {
        for case in CASES {
            case();
        }
    }
}
