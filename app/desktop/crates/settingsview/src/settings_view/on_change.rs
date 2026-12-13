use gpui::Context;
use settings::Change;

use crate::settings_view::SettingsView;

impl SettingsView {
    pub(crate) fn on_change(
        &mut self,
        change: &Change,
        cx: &mut Context<'_, Self>,
    ) {
        match change {
            Change::Setting(key, value) => self.state.remote_changed(key, value.clone()),
            Change::Cleared(key) => self.state.remote_cleared(key),
            Change::EngineHost => self.state.follow_engine_host(self.settings.snapshot()),
            Change::Extensions => self.follow_schema(),
            _ => {},
        }
        self.fields.sync(&self.state, cx);
        self.sync_webview();
        cx.notify();
    }

    fn follow_schema(&mut self) {
        let schema = self.schemas.as_ref().and_then(|source| source());
        if let Some(schema) = schema {
            self.state.follow_schema(schema);
        }
    }
}
