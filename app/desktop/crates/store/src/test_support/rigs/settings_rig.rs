use std::sync::{Arc, Mutex, PoisonError};

use settings::{Change, Key, Records, Value};
use tokio::runtime::Handle;
use tokio::sync::Notify;

use crate::extensions::HostExtensionSet;
use crate::model::live::ChangeSignal;
use crate::model::live::Fleet;
use crate::model::live::HostSlot;
use crate::model::live::HostSpec;
use crate::model::live::Hub;
use crate::model::live::LinkState;
use crate::model::live::{Outcome, OutcomeSink};
use crate::store::SystemFonts;
use crate::store::settings_core::SettingsCore;
use crate::store::settings_core::storage::file_store::json_file::JsonFile;
use crate::store::settings_core::storage::parts::Parts;
use crate::test_support::quiet_wiring;
use crate::test_support::{FakeDaemon, FakeFiles, state, store_of};

pub(crate) const SETTINGS_PATH: &str = "/state/settings.json";

pub(crate) const PROVIDERS: &str = r#"[{"id":"claude","displayName":"Claude","enabled":true,"mcpEnabled":true,"connected":true},{"id":"codex","enabled":true,"mcpEnabled":true}]"#;

pub(crate) type Route = (&'static str, &'static str, &'static str);

pub(crate) const AGENTS: Route = ("GET", "/v1/providers", PROVIDERS);
pub(crate) const AGENTS_PUT: Route = ("PUT", "/v1/providers", PROVIDERS);
pub(crate) const LEVEL_GUARDED: Route = (
    "GET",
    "/v1/providers/permission-level",
    r#"{"level":"guarded"}"#,
);
pub(crate) const LEVEL_TRUSTED: Route = (
    "GET",
    "/v1/providers/permission-level",
    r#"{"level":"trusted"}"#,
);
pub(crate) const KILL_PATH: &str = "/v1/spaces/p/threads/bo/kill";
pub(crate) const KILL: Route = ("POST", KILL_PATH, "{}");

pub(crate) const BOX_PROVIDERS_PATH: &str = "/v1/providers";
const BOX_AGENTS: &str = r#"[{"id":"far","enabled":true,"mcpEnabled":true}]"#;

pub(crate) fn box_daemon() -> Arc<FakeDaemon> {
    let daemon = FakeDaemon::shared();
    daemon.ok("GET", BOX_PROVIDERS_PATH, BOX_AGENTS);
    daemon.ok(LEVEL_GUARDED.0, LEVEL_GUARDED.1, LEVEL_GUARDED.2);
    daemon
}

pub(crate) fn box_slot(daemon: Arc<dyn protocol::DaemonTransport>) -> HostSlot {
    let spec = HostSpec {
        id: "box".into(),
        name: "box".into(),
        endpoint: Some("box:3737".into()),
    };
    let host =
        protocol::HostId::new("box").unwrap_or_else(|error| panic!("box is a host id: {error}"));
    let mut slot = crate::test_support::slot_on(spec, daemonapi::Client::new(daemon, host));
    slot.store = store_of(&BOX_ROWS);
    slot.link = LinkState::Live;
    slot
}

pub(crate) fn ids(
    core: &SettingsCore,
    source: &str,
) -> Option<Vec<String>> {
    let Records::Ready(records) = core.records(source) else {
        return None;
    };
    let ids = records.iter().map(|record| record.id().to_owned());
    Some(ids.collect())
}

pub(crate) fn level(core: &SettingsCore) -> Option<String> {
    let value = core.get(&Key::new("defaultPermissionLevel"))?;
    value.as_text().map(str::to_owned)
}

const BOX_ROWS: [(&str, &str, &str); 2] = [
    ("space", "bp", r#"{"id":"bp","name":"Far","order":0}"#),
    (
        "thread",
        "bc",
        r#"{"thread":"bc","spaceId":"bp","title":"Remote","liveRunnerId":"run"}"#,
    ),
];

pub(crate) struct SettingsRig {
    pub(crate) core: Arc<SettingsCore>,
    pub(crate) daemon: Arc<FakeDaemon>,
    pub(crate) extensions: Arc<FakeDaemon>,
    pub(crate) files: Arc<FakeFiles>,
    pub(crate) told: Told,
    changed: Arc<Notify>,
}

fn desk_with(extensions: &Arc<FakeDaemon>) -> crate::model::live::HostDesk {
    crate::model::live::HostDesk {
        extensions: Arc::new(HostExtensionSet::new(Arc::<FakeDaemon>::clone(extensions))),
        ..crate::test_support::desk()
    }
}

impl SettingsRig {
    pub(crate) fn open(routes: &[Route]) -> Self {
        Self::open_on(LinkState::Live, routes)
    }

    pub(crate) fn open_on(
        link: LinkState,
        routes: &[Route],
    ) -> Self {
        Self::open_seeded((link, routes), (None, Vec::new()))
    }

    pub(crate) fn open_seeded(
        (link, routes): (LinkState, &[Route]),
        (stored, hosts): (Option<&str>, Vec<HostSlot>),
    ) -> Self {
        let (mut state, daemon) = state();
        for slot in hosts {
            state.add_host(slot);
        }
        for (method, path, data) in routes {
            daemon.ok(method, path, data);
        }
        let files: Arc<FakeFiles> = Arc::default();
        if let Some(text) = stored {
            files.put(SETTINGS_PATH, text.as_bytes());
        }
        let (signal, changed) = listener();
        let (outcome, told) = recorder();
        let hub = Hub::new(state, Arc::clone(&signal));
        hub.edit(|state| state.link("local", link));
        let transport: Arc<dyn protocol::DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let fleet = Fleet::new(&Handle::current(), &hub, quiet_wiring(&transport));
        let extensions = FakeDaemon::shared();
        let desk = desk_with(&extensions);
        let wiring = Parts {
            file: JsonFile::new(SETTINGS_PATH.into(), Arc::<FakeFiles>::clone(&files)),
            fleet,
            desk,
            hub,
            handle: Handle::current(),
            signal,
            fonts: SystemFonts::default(),
            outcome,
        };
        let core = SettingsCore::open(wiring).unwrap();
        Self {
            core,
            daemon,
            extensions,
            files,
            told,
            changed,
        }
    }

    pub(crate) async fn changes_until(
        &self,
        done: impl Fn(&[Change]) -> bool,
    ) -> Vec<Change> {
        let mut all = self.core.take_changes();
        while !done(&all) {
            self.changed.notified().await;
            all.extend(self.core.take_changes());
        }
        all
    }

    pub(crate) async fn called(
        &self,
        path: &str,
    ) {
        let heard = |daemon: &FakeDaemon| daemon.seen().iter().any(|call| call.path == path);
        while !(heard(&self.daemon) || heard(&self.extensions)) {
            tokio::task::yield_now().await;
        }
    }

    pub(crate) async fn with_box(daemon: &Arc<FakeDaemon>) -> Self {
        let rig = Self::open(&[LEVEL_TRUSTED, AGENTS]);
        rig.pair_box(Arc::<FakeDaemon>::clone(daemon));
        rig.until(|core| ids(core, "agents").is_some() && level(core).is_some())
            .await;
        rig
    }

    pub(crate) fn pair_box(
        &self,
        daemon: Arc<dyn protocol::DaemonTransport>,
    ) {
        let slot = box_slot(daemon);
        self.core.hub.edit(|state| state.add_host(slot));
    }

    pub(crate) async fn until(
        &self,
        ready: impl Fn(&SettingsCore) -> bool,
    ) {
        while !ready(&self.core) {
            self.changed.notified().await;
        }
    }

    pub(crate) async fn agents_ready(&self) {
        self.changes_until(agents_ready).await;
    }

    pub(crate) fn announced(
        &self,
        key: &str,
        text: &str,
    ) -> bool {
        self.core
            .take_changes()
            .contains(&Change::Setting(Key::new(key), Value::Text(text.into())))
    }
}

fn listener() -> (ChangeSignal, Arc<Notify>) {
    let changed = Arc::new(Notify::new());
    let wake = Arc::clone(&changed);
    (Arc::new(move || wake.notify_one()), changed)
}

type Told = Arc<Mutex<Vec<Outcome>>>;

fn recorder() -> (OutcomeSink, Told) {
    let told = Arc::new(Mutex::new(Vec::new()));
    let heard = Arc::clone(&told);
    let sink: OutcomeSink = Arc::new(move |said| {
        heard
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .push(said);
    });
    (sink, told)
}

pub(crate) fn agents_ready(changes: &[Change]) -> bool {
    changes.contains(&Change::Records("agents".into()))
}
