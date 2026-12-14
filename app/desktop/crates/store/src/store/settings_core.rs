mod agents;
mod devices;
mod engine_target;
mod extension_sources;
pub(crate) mod json_file;
mod lists;
mod live_records;
mod loadable;
pub(crate) mod parts;
mod reads;
mod settings_adapter;
mod settings_writer;
mod system_fonts;

pub(crate) use json_file::JsonFile;
pub(crate) use loadable::Loadable;
pub(crate) use parts::Parts;
pub use settings_adapter::SettingsAdapter;
pub use system_fonts::SystemFonts;

use std::collections::BTreeMap;
use std::sync::atomic::AtomicU64;
use std::sync::{Arc, Mutex, PoisonError};

use settings::{Change, Error, Key, Snapshot, Value, Values};
use tokio::runtime::Handle;

use crate::extensions::HostExtensionSet;
use crate::live::ChangeSignal;
use crate::live::Hub;
use crate::live::Provider;
use crate::live::Roster;
use crate::live::SettingScope;
use crate::live::State;
use crate::live::{Outcome, OutcomeSink};
use crate::store::settings_core::agents::descriptor_report::DescriptorReport;
use crate::store::settings_core::agents::permission_key::PERMISSION;
use crate::store::settings_core::devices::device::Device;
use crate::store::settings_core::settings_writer::SettingsWriter;
use crate::store::settings_core::system_fonts::choices as font_choices;

pub(crate) const AGENTS: &str = "agents";
pub(crate) const SESSIONS: &str = "sessions";
pub(crate) const HOSTS: &str = "hosts";
pub(crate) const DESCRIPTORS: &str = "descriptors";
const UPLOAD_DESCRIPTOR: &str = "agents.uploadDescriptor";
const ADD_HOST: &str = "hosts.add";
const ADD_DEVICE: &str = "devices.add";
const DAEMON_HELD: [&str; 4] = [
    PERMISSION,
    settings::DEVICE_CONNECTIONS,
    settings::DEVICE_ADDRESS,
    settings::DEVICE_LISTENING,
];
const CLEAR_BROWSING_DATA: &str = "browser.clearData";
// PLATFORM: linux: browser tabs share the app's own storage, so only macOS clears browsing data.
const CLEARS_BROWSING_DATA: bool = cfg!(target_os = "macos");

pub(crate) struct SettingsCore {
    writer: SettingsWriter,
    pub(crate) values: Mutex<BTreeMap<String, Value>>,
    pub(crate) agents: Mutex<Loadable<Vec<Provider>>>,
    pub(crate) agents_revision: AtomicU64,
    pub(crate) descriptors: Mutex<Loadable<Vec<DescriptorReport>>>,
    pub(crate) devices: Mutex<Loadable<Vec<Device>>>,
    outbox: Mutex<Vec<Change>>,
    pub(crate) hub: Arc<Hub>,
    pub(crate) handle: Handle,
    pub(crate) signal: ChangeSignal,
    fonts: SystemFonts,
    pub(crate) outcome: OutcomeSink,
    pub(crate) roster: Arc<Roster>,
    pub(crate) extensions: Arc<HostExtensionSet>,
}

impl std::fmt::Debug for SettingsCore {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("SettingsCore")
            .finish_non_exhaustive()
    }
}

pub(crate) fn locked<T>(mutex: &Mutex<T>) -> std::sync::MutexGuard<'_, T> {
    mutex.lock().unwrap_or_else(PoisonError::into_inner)
}

impl SettingsCore {
    pub(crate) fn open(wiring: Parts) -> Result<Arc<Self>, crate::error::Error> {
        let values = wiring.file.load()?;
        let writer = SettingsWriter::start(wiring.file, Arc::clone(&wiring.outcome))
            .map_err(crate::error::Error::Writer)?;
        let extensions = Arc::clone(&wiring.desk.extensions);
        let roster = Roster::new(
            (wiring.fleet, wiring.desk),
            (Arc::clone(&wiring.outcome), Arc::clone(&wiring.signal)),
        );
        let core = Arc::new(Self {
            writer,
            values: Mutex::new(values),
            agents: Mutex::new(Loadable::Loading),
            agents_revision: AtomicU64::new(0),
            descriptors: Mutex::new(Loadable::Loading),
            devices: Mutex::new(Loadable::Loading),
            outbox: Mutex::new(Vec::new()),
            hub: wiring.hub,
            handle: wiring.handle,
            signal: wiring.signal,
            fonts: wiring.fonts,
            outcome: wiring.outcome,
            roster,
            extensions,
        });
        core.follow_engine_hosts();
        core.follow_extensions();
        core.refresh();
        Ok(core)
    }

    pub(crate) fn refresh(self: &Arc<Self>) {
        let Some(target) = self.engine_target() else {
            return;
        };
        let core = Arc::clone(self);
        self.handle.spawn(async move {
            core.when_the_daemon_answers(&target).await;
            core.read_permission(&target).await;
            core.read_agents(&target).await;
            core.read_descriptors(&target).await;
            core.read_access(&target).await;
            core.read_devices(&target).await;
        });
    }

    pub(crate) fn push(
        &self,
        change: Change,
    ) {
        locked(&self.outbox).push(change);
        (self.signal)();
    }

    pub(crate) fn take_changes(&self) -> Vec<Change> {
        std::mem::take(&mut *locked(&self.outbox))
    }

    pub(crate) fn snapshot(&self) -> Snapshot {
        let mut values = Values::default();
        for (key, value) in locked(&self.values).iter() {
            values.set(Key::new(key.as_str()), value.clone());
        }
        for (key, value) in self.extension_values() {
            values.set(Key::new(key), value);
        }
        let offered = CLEARS_BROWSING_DATA.then_some(CLEAR_BROWSING_DATA);
        let (hosts, chosen) = self
            .hub
            .read(|state| (state.engine_hosts(), state.engine_id()));
        offered
            .into_iter()
            .fold(Snapshot::new(values), Snapshot::with_capability)
            .with_engine_hosts(hosts, &chosen)
            .with_choices("fonts", font_choices::fonts(&self.fonts))
            .with_choices("monoFonts", font_choices::monospace(&self.fonts))
            .with_choices("terminalFonts", font_choices::monospace(&self.fonts))
    }

    pub(crate) fn get(
        &self,
        key: &Key,
    ) -> Option<Value> {
        let scope = self.hub.read(State::setting_scope);
        self.get_on(key, &scope)
    }

    pub(crate) fn get_on(
        &self,
        key: &Key,
        scope: &SettingScope,
    ) -> Option<Value> {
        let held = locked(&self.values).get(key.as_str()).cloned();
        held.or_else(|| {
            let (_, value) = self
                .extension_values_on(scope)
                .into_iter()
                .find(|(held, _)| held == key.as_str())?;
            Some(value)
        })
    }

    pub(crate) fn set(
        self: &Arc<Self>,
        key: &Key,
        value: Value,
    ) {
        if self.put_extension_setting(key, &value) {
            return;
        }
        let level = value.as_text().unwrap_or_default().to_owned();
        let announced = value.clone();
        let target = self.engine_target();
        let previous = self.store(key, value);
        match (key.as_str(), target) {
            (PERMISSION, Some(target)) => self.send_permission(target, previous, level),
            (settings::DEVICE_CONNECTIONS, Some(target)) => self.send_access(target, previous),
            (PERMISSION | settings::DEVICE_CONNECTIONS, None) => {},
            _ => self.push(Change::Setting(key.clone(), announced)),
        }
    }

    fn store(
        &self,
        key: &Key,
        value: Value,
    ) -> Option<Value> {
        let mut values = locked(&self.values);
        let previous = values.insert(key.as_str().to_owned(), value);
        if !DAEMON_HELD.contains(&key.as_str()) {
            let mut local = values.clone();
            local.retain(|key, _| !DAEMON_HELD.contains(&key.as_str()));
            self.writer.submit(local);
        }
        previous
    }

    pub(crate) fn flush(&self) {
        self.writer.flush();
    }

    pub(crate) fn invoke(
        &self,
        id: &str,
    ) -> Result<(), Error> {
        let asked = match id {
            UPLOAD_DESCRIPTOR => Outcome::PickDescriptor,
            ADD_HOST => Outcome::PairHost,
            ADD_DEVICE => Outcome::AddDevice,
            CLEAR_BROWSING_DATA => Outcome::ClearBrowsingData,
            other => return Err(Error::Unavailable(format!("{other} is not available here"))),
        };
        (self.outcome)(asked);
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{AGENTS, LEVEL_GUARDED, SETTINGS_PATH, SettingsRig};

    const DEADLINE: std::time::Duration = std::time::Duration::from_secs(5);

    fn set_modes_on_a_thread(core: &Arc<SettingsCore>) -> std::sync::mpsc::Receiver<()> {
        let core = Arc::clone(core);
        let (done, finished) = std::sync::mpsc::channel();
        std::thread::spawn(move || {
            core.set(&Key::new("themeMode"), Value::Text("dark".into()));
            core.set(&Key::new("themeMode"), Value::Text("light".into()));
            done.send(()).unwrap_or_default();
        });
        finished
    }

    #[tokio::test]
    async fn a_setting_is_read_and_announced_at_once_while_the_disk_is_slow_and_the_last_one_is_saved()
     {
        let rig = SettingsRig::open(&[LEVEL_GUARDED, AGENTS]);
        rig.agents_ready().await;
        rig.files.hold_writes();
        let returned = set_modes_on_a_thread(&rig.core).recv_timeout(DEADLINE);
        let read = rig.core.get(&Key::new("themeMode"));
        rig.files.release_writes();
        assert!(returned.is_ok(), "setting a value waited on the disk");
        assert_eq!(read, Some(Value::Text("light".into())));
        assert!(rig.announced("themeMode", "light"));
        rig.core.flush();
        let saved = rig.files.text(std::path::Path::new(SETTINGS_PATH)).unwrap();
        assert!(
            saved.contains("light") && !saved.contains("dark") && !saved.contains(PERMISSION),
            "{saved}"
        );
    }

    fn read_inside_the_hub_on_a_thread(
        core: &Arc<SettingsCore>
    ) -> std::sync::mpsc::Receiver<Option<Value>> {
        let (hub, reading) = (Arc::clone(&core.hub), Arc::clone(core));
        hub.read(|state| {
            state
                .settings
                .install(move |key, scope| reading.get_on(key, scope));
        });
        let (done, finished) = std::sync::mpsc::channel();
        std::thread::spawn(move || {
            let read = hub.read(|state| state.setting("chatIsDefaultPresentation"));
            done.send(read).unwrap_or_default();
        });
        finished
    }

    #[tokio::test]
    async fn an_unset_setting_is_readable_from_inside_a_hub_read() {
        let rig = SettingsRig::open(&[]);
        let read = read_inside_the_hub_on_a_thread(&rig.core).recv_timeout(DEADLINE);
        assert_eq!(read, Ok(None));
    }

    #[tokio::test]
    async fn the_backend_actions_ask_the_shell_and_an_unknown_one_is_unavailable() {
        let rig = SettingsRig::open(&[]);
        assert!(rig.core.invoke("hosts.add").is_ok());
        assert!(rig.core.invoke("browser.clearData").is_ok());
        assert!(rig.core.invoke("hosts.bogus").is_err());
        assert_eq!(
            *locked(&rig.told),
            [Outcome::PairHost, Outcome::ClearBrowsingData]
        );
        let snapshot = rig.core.snapshot();
        let offered = snapshot.clone().with_capability(CLEAR_BROWSING_DATA) == snapshot;
        assert_eq!(
            offered, CLEARS_BROWSING_DATA,
            "develop clears browsing data on macOS only"
        );
    }
}
