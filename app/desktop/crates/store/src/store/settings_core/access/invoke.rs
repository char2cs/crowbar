use settings::Error;

use crate::model::live::Outcome;
use crate::store::settings_core::SettingsCore;

const UPLOAD_DESCRIPTOR: &str = "agents.uploadDescriptor";
const ADD_HOST: &str = "hosts.add";
const ADD_DEVICE: &str = "devices.add";
pub(crate) const CLEAR_BROWSING_DATA: &str = "browser.clearData";
pub(crate) const CLEARS_BROWSING_DATA: bool = cfg!(target_os = "macos");

impl SettingsCore {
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
    use crate::store::settings_core::locked;
    use crate::test_support::SettingsRig;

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
