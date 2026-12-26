use settings::EngineHost;

use crate::model::live::state::State;
use crate::model::live::{HostSlot, SettingScope};

impl State {
    pub(crate) fn engine_slot(&self) -> Option<&HostSlot> {
        self.hosts.iter().find(|slot| match &self.engine_host {
            Some(id) => slot.spec.id == *id,
            None => slot.spec.endpoint.is_none(),
        })
    }

    pub(crate) fn engine_client(&self) -> Option<daemonapi::Client> {
        self.engine_slot().map(|slot| slot.client.clone())
    }

    pub(crate) fn engine_hosts(&self) -> Vec<EngineHost> {
        self.hosts
            .iter()
            .map(|slot| EngineHost {
                id: slot.spec.id.clone(),
                name: slot.spec.name.clone(),
            })
            .collect()
    }

    pub(crate) fn engine_id(&self) -> String {
        let slot = self.engine_slot();
        slot.map_or_default(|slot| slot.spec.id.clone())
    }

    pub(crate) fn setting_scope(&self) -> SettingScope {
        SettingScope {
            engine: self.engine_id(),
            space: crate::model::sidebar::reads::active_project(self)
                .map(|project| project.as_str().to_owned()),
        }
    }

    pub(crate) fn setting(
        &self,
        key: &str,
    ) -> Option<settings::Value> {
        self.settings.get(key, &self.setting_scope())
    }

    pub(crate) fn engine_stranded(&self) -> bool {
        self.engine_host.is_some() && self.engine_slot().is_none()
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::state;

    type Case = (Option<&'static str>, &'static str, bool);

    #[test]
    fn no_choice_is_this_computer_and_a_missing_choice_is_stranded() {
        const CASES: &[Case] = &[(None, "local", false), (Some("gone"), "", true)];
        for &(chosen, id, stranded) in CASES {
            let (mut state, _) = state();
            state.engine_host = chosen.map(str::to_owned);
            assert_eq!(state.engine_id(), id, "{chosen:?}");
            assert_eq!(state.engine_stranded(), stranded, "{chosen:?}");
            assert_eq!(state.engine_client().is_some(), !stranded, "{chosen:?}");
            assert_eq!(state.engine_hosts().len(), 1);
        }
    }
}
