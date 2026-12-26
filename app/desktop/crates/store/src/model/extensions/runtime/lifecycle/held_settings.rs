use std::collections::BTreeMap;

use crate::extensions::declaration::declared::surface::setting_decl::SettingDecl;
use crate::extensions::declaration::views::settings_page::setting_view::SettingView;
use crate::extensions::runtime::host::host_extensions::HostExtensions;
use crate::extensions::runtime::lifecycle::state::held_setting::HeldSetting;

type SettingSlot = (String, Option<String>);

#[derive(Debug, Default)]
pub(crate) struct HeldSettings(BTreeMap<SettingSlot, HeldSetting>);

impl HeldSettings {
    pub(crate) fn of(read: &[SettingView]) -> Self {
        Self(
            read.iter()
                .map(|view| (view.slot(), HeldSetting::of(view)))
                .collect(),
        )
    }

    pub(crate) fn replace(
        &mut self,
        id: &str,
        read: &[SettingView],
    ) {
        let own = format!("{id}.");
        self.0.retain(|(key, _), _| !key.starts_with(&own));
        let fresh = Self::of(read).0.into_iter();
        self.0
            .extend(fresh.filter(|((key, _), _)| key.starts_with(&own)));
    }

    pub(crate) fn get(
        &self,
        key: &str,
        space: Option<&str>,
    ) -> Option<&HeldSetting> {
        self.0.get(&(key.to_owned(), space.map(str::to_owned)))
    }

    pub(crate) fn swap(
        &mut self,
        slot: SettingSlot,
        next: Option<HeldSetting>,
    ) -> Option<HeldSetting> {
        match next {
            Some(held) => self.0.insert(slot, held),
            None => self.0.remove(&slot),
        }
    }

    pub(crate) fn reset_anywhere(
        &self,
        key: &str,
    ) -> bool {
        self.0
            .iter()
            .any(|((held, _), setting)| held == key && setting.reset)
    }
}

impl HostExtensions {
    pub(crate) fn declared_settings(&self) -> Vec<SettingDecl> {
        self.rows()
            .into_iter()
            .flat_map(|row| row.settings)
            .collect()
    }

    pub(crate) fn is_reset(
        &self,
        key: &str,
        space: Option<&str>,
    ) -> bool {
        let registry = self.held();
        registry
            .settings
            .get(key, space)
            .is_some_and(|held| held.reset)
    }

    pub(crate) fn reset_anywhere(
        &self,
        key: &str,
    ) -> bool {
        self.held().settings.reset_anywhere(key)
    }
}

#[cfg(test)]
mod tests {
    use serde_json::Value;

    use super::*;

    fn read(text: &str) -> Vec<SettingView> {
        serde_json::from_str(text).unwrap()
    }

    #[test]
    fn a_change_reads_that_extensions_settings_again_and_no_others() {
        let mut held = HeldSettings::of(&read(
            r#"[{"key":"dw.a","value":"1"},{"key":"dwx.a","value":"1"}]"#,
        ));
        held.replace(
            "dw",
            &read(r#"[{"key":"dw.a","value":"0","reset":true},{"key":"dwx.a","value":"2"}]"#),
        );
        let seen = ["dw.a", "dwx.a"].map(|key| {
            let setting = held.get(key, None);
            (
                setting.map(|setting| setting.value.clone()),
                setting.is_some_and(|setting| setting.reset),
                held.reset_anywhere(key),
            )
        });
        let number = |value: u8| Some(Value::from(value));
        assert_eq!(seen, [(number(0), true, true), (number(1), false, false)]);
    }
}
