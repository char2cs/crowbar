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

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use settings::{
        Change, ExtensionSpec, FakeBackend, PageId, Snapshot, Values, schema_with_extensions,
    };

    use crate::settings_view::{SettingsView, ViewConfig};

    fn opens_dw(
        view: &mut SettingsView,
        cx: &mut gpui::Context<'_, SettingsView>,
    ) -> bool {
        view.show_page(&PageId::from("extension-dw"), cx);
        view.state.page().map(|page| page.id().as_str()) == Some("extension-dw")
    }

    #[gpui::test]
    fn an_extensions_change_rebuilds_the_pages_from_the_schema_source(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let backend = FakeBackend::new(Snapshot::new(Values::default()));
        let before = schema_with_extensions(&[ExtensionSpec::new("git", "Git")]).unwrap();
        let after = [
            ExtensionSpec::new("git", "Git"),
            ExtensionSpec::new("dw", "Workflows"),
        ];
        let config = ViewConfig::new(before, Rc::new(backend.clone()), Rc::new(backend))
            .schemas(Rc::new(move || schema_with_extensions(&after).ok()));
        let (view, cx) = cx.add_window_view(|window, cx| SettingsView::new(config, window, cx));
        assert!(!view.update(cx, opens_dw));
        view.update(cx, |view, cx| view.on_change(&Change::Extensions, cx));
        assert!(view.update(cx, opens_dw));
    }
}
