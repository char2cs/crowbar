use std::sync::Arc;

use crate::error::{Error, Result};
use crate::model::live::ChangeSignal;
use crate::model::live::State;
use crate::store::Store;
use crate::store::pair::pairing::device_offer::DeviceOffer;
use crate::store::pair::pairing::pairing_session::PairingSession;
use crate::store::settings_core::JsonFile;
use crate::store::settings_core::Parts;
use crate::store::settings_core::SystemFonts;
use crate::store::settings_core::{SettingsAdapter, SettingsCore};
use crate::store::spaces::folder_browse::FolderBrowse;
use crate::store::spaces::folder_browse::{FolderChoice, folder_choice};

const NO_ENGINE_HOST: &str = "the chosen host is not followed";

impl Store {
    pub fn folder_choice(&self) -> FolderChoice {
        self.hub.read(folder_choice::of)
    }

    pub fn folder_browse(
        &self,
        signal: ChangeSignal,
    ) -> Result<Arc<FolderBrowse>> {
        FolderBrowse::open((&self.hub, &self.commands.handle), signal)
    }

    pub fn folder_browse_on(
        &self,
        host: &str,
        signal: ChangeSignal,
    ) -> Result<Arc<FolderBrowse>> {
        FolderBrowse::open_on((&self.hub, &self.commands.handle), host, signal)
    }

    pub fn settings(
        &self,
        file: std::path::PathBuf,
        signal: ChangeSignal,
        fonts: SystemFonts,
    ) -> Result<SettingsAdapter> {
        let core = SettingsCore::open(Parts {
            file: JsonFile::new(file, Arc::clone(&self.commands.files)),
            hub: Arc::clone(&self.hub),
            handle: self.commands.handle.clone(),
            signal,
            fonts,
            outcome: Arc::clone(&self.commands.outcome),
            fleet: Arc::clone(&self.fleet),
            desk: self.desk.clone(),
        })?;
        let reading = Arc::clone(&core);
        self.settings
            .install(move |key, scope| reading.get_on(key, scope));
        Ok(SettingsAdapter::new(core))
    }

    pub fn device_offer(
        &self,
        signal: ChangeSignal,
    ) -> Result<Arc<DeviceOffer>> {
        let chosen = self
            .hub
            .read(State::engine_client)
            .ok_or_else(|| Error::Stream(NO_ENGINE_HOST.to_owned()))?;
        Ok(DeviceOffer::start(
            chosen,
            self.commands.handle.clone(),
            signal,
            chrono::Utc::now,
        ))
    }

    pub fn pairing(
        &self,
        signal: ChangeSignal,
    ) -> Arc<PairingSession> {
        PairingSession::new((Arc::clone(&self.fleet), self.desk.clone()), signal)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{FakeDaemon, desk, quiet};

    #[tokio::test]
    async fn the_dialogs_open_on_a_data_layer_that_follows_a_local_host() {
        let transport: Arc<dyn protocol::DaemonTransport> = FakeDaemon::shared();
        let spec = crate::model::live::HostSpec {
            id: "local".into(),
            name: "This computer".into(),
            endpoint: None,
        };
        let wiring = crate::store::pair::ports::Ports {
            desk: desk(),
            signal: quiet(),
            outcome: Arc::new(|_| ()),
            longest_wait: crate::test_support::LONGEST_WAIT,
        };
        let data = Store::start(
            &tokio::runtime::Handle::current(),
            &transport,
            vec![spec],
            wiring,
        );
        assert_eq!(data.folder_choice(), FolderChoice::Native);
        assert!(data.pairing(quiet()).state().error.is_none());
        assert!(data.folder_browse_on("ghost", quiet()).is_err());
    }
}
