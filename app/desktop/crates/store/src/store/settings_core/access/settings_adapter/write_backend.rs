use settings::{Error, Key, Value, Write};

use crate::store::settings_core::access::settings_adapter::SettingsAdapter;

impl Write for SettingsAdapter {
    fn set(
        &self,
        key: &Key,
        value: Value,
    ) -> Result<(), Error> {
        self.core.set(key, value);
        Ok(())
    }

    fn invoke(
        &self,
        id: &str,
    ) -> Result<(), Error> {
        self.core.invoke(id)
    }

    fn choose_engine_host(
        &self,
        id: &str,
    ) -> Result<(), Error> {
        self.core.choose_engine_host(id)
    }
}

#[cfg(test)]
mod tests {
    use settings::Read;

    use super::*;
    use crate::test_support::SettingsRig;

    #[tokio::test]
    async fn a_written_setting_reads_back_and_an_action_reaches_the_core() {
        let rig = SettingsRig::open(&[]);
        let adapter = SettingsAdapter::new(std::sync::Arc::clone(&rig.core));
        adapter
            .set(&Key::new("tabSize"), Value::Number(4.0))
            .unwrap();
        assert_eq!(adapter.get(&Key::new("tabSize")), Some(Value::Number(4.0)));
        assert!(adapter.invoke("hosts.add").is_ok());
        assert!(adapter.invoke("hosts.bogus").is_err());
    }
}
