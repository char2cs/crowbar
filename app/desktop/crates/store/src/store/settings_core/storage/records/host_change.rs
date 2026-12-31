use settings::{Error, RecordCommand};

use crate::store::settings_core::storage::records::lists::unchangeable;
use crate::store::settings_core::storage::records::live_hosts::{RECONNECT, REMOVE_ANYWAY, REVOKE};
use crate::store::settings_core::{HOSTS, SettingsCore};

const NAMELESS: &str = "A computer needs a name.";

impl SettingsCore {
    pub(super) fn change_host(
        &self,
        host: &str,
        command: RecordCommand,
    ) -> Result<(), Error> {
        let action = match command {
            RecordCommand::Rename { to } => return self.rename_host(host, to.trim()),
            RecordCommand::Run { action } => action,
            _ => return Err(unchangeable(HOSTS)),
        };
        match action.as_str() {
            REVOKE => self.roster.revoke(&self.handle, host),
            REMOVE_ANYWAY => self.roster.remove_anyway(&self.handle, host),
            RECONNECT => self.roster.reconnect(host),
            _ => return Err(unchangeable(HOSTS)),
        }
        Ok(())
    }

    fn rename_host(
        &self,
        host: &str,
        name: &str,
    ) -> Result<(), Error> {
        if name.is_empty() {
            return Err(Error::Unavailable(NAMELESS.to_owned()));
        }
        let renamed = self.roster.rename(host, name);
        renamed.map_err(|error| Error::Unavailable(error.reason()))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::SettingsRig;

    fn run(action: &str) -> RecordCommand {
        RecordCommand::Run {
            action: action.into(),
        }
    }

    fn rename(to: &str) -> RecordCommand {
        RecordCommand::Rename { to: to.into() }
    }

    #[tokio::test]
    async fn a_host_takes_a_name_and_the_actions_it_offers() {
        let rig = SettingsRig::open(&[]);
        let toggled = RecordCommand::SetFlag {
            flag: "enabled".into(),
            on: true,
        };
        let cases = [
            (rename(" Garage "), true),
            (rename("  "), false),
            (run(RECONNECT), true),
            (run("dance"), false),
            (toggled, false),
        ];
        let took = |command| rig.core.apply(HOSTS, "local", command).is_ok();
        assert_eq!(
            cases.clone().map(|(command, _)| took(command)),
            cases.map(|(_, taken)| taken)
        );
        let hosts = rig.core.records(HOSTS);
        assert!(matches!(hosts, settings::Records::Ready(hosts) if hosts[0].title() == "Garage"));
    }
}
