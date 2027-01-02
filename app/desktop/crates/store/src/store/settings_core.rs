mod access;
mod agents;
mod devices;
mod extension_sources;
mod git_carry;
pub(crate) mod storage;
mod theme_handover;

pub use access::settings_adapter::SettingsAdapter;
pub(crate) use storage::file_store::json_file::JsonFile;
pub(crate) use storage::loadable::Loadable;
pub(crate) use storage::parts::Parts;
pub use storage::system_fonts::SystemFonts;

use std::collections::BTreeMap;
use std::sync::atomic::AtomicU64;
use std::sync::{Arc, Mutex, PoisonError};

use settings::{Change, Key, Snapshot, Value, Values};
use tokio::runtime::Handle;

use crate::extensions::HostExtensionSet;
use crate::model::live::Asked;
use crate::model::live::ChangeSignal;
use crate::model::live::Hub;
use crate::model::live::OutcomeSink;
use crate::model::live::Provider;
use crate::model::live::Roster;
use crate::model::live::SettingScope;
use crate::model::live::State;
use crate::store::settings_core::agents::descriptor::descriptor_report::DescriptorReport;
use crate::store::settings_core::agents::permission::permission_key::PERMISSION;
use crate::store::settings_core::devices::device::Device;
use crate::store::settings_core::storage::file_store::settings_writer::SettingsWriter;
use crate::store::settings_core::storage::font_choices;

pub(crate) const AGENTS: &str = "agents";
pub(crate) const SESSIONS: &str = "sessions";
pub(crate) const HOSTS: &str = "hosts";
pub(crate) const DESCRIPTORS: &str = "descriptors";
const DAEMON_HELD: [&str; 5] = [
    PERMISSION,
    settings::DEVICE_CONNECTIONS,
    settings::DEVICE_ADDRESS,
    settings::DEVICE_LISTENING,
    settings::DEVICE_CONNECTIONS_ERROR,
];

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
        core.follow_git_carry();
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
        let offered =
            access::invoke::CLEARS_BROWSING_DATA.then_some(access::invoke::CLEAR_BROWSING_DATA);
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
        let name = key.as_str().to_owned();
        let asked = Asked::Setting(key.clone());
        let previous = self.edit_saved(Some(asked), |values| values.insert(name, value));
        match (key.as_str(), target) {
            (PERMISSION, Some(target)) => self.send_permission(target, previous, level),
            (settings::DEVICE_CONNECTIONS, Some(target)) => self.send_access(target, previous),
            (PERMISSION | settings::DEVICE_CONNECTIONS, None) => {},
            _ => self.push(Change::Setting(key.clone(), announced)),
        }
    }

    pub(crate) fn edit_saved<R>(
        &self,
        asked: Option<Asked>,
        edit: impl FnOnce(&mut BTreeMap<String, Value>) -> R,
    ) -> R {
        let saved = |values: &BTreeMap<String, Value>| {
            let mut local = values.clone();
            local.retain(|key, _| !DAEMON_HELD.contains(&key.as_str()));
            local
        };
        let mut values = locked(&self.values);
        let before = saved(&values);
        let made = edit(&mut values);
        let after = saved(&values);
        if before != after {
            self.writer.submit((after, asked));
        }
        made
    }

    pub(crate) fn flush(&self) {
        self.writer.flush();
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
}
