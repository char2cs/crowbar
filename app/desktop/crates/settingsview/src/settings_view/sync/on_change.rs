use gpui::Context;
use settings::{AGENT_RECORDS, Change};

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
            Change::Records(source) if source == AGENT_RECORDS => self.follow_agents(),
            _ => {},
        }
        self.fields.sync(&self.state, cx);
        self.settle();
        cx.notify();
    }

    pub(crate) fn follow_agents(&mut self) {
        self.state
            .follow_agents(&self.records.records(AGENT_RECORDS));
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
        AGENT_RECORDS, Change, ExtensionSpec, FakeBackend, PageId, Record, Records, Snapshot,
        Values, default_schema, schema_with_extensions,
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

    #[gpui::test]
    fn an_agent_is_found_by_its_name_when_listed_at_the_start_or_later(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let listed = |title| Records::Ready(vec![Record::new("mine", title)]);
        let backend = FakeBackend::default().with_records(AGENT_RECORDS, listed("Zyx"));
        let schema = default_schema().unwrap();
        let config = ViewConfig::new(schema, Rc::new(backend.clone()), Rc::new(backend.clone()));
        let (view, cx) = cx.add_window_view(|window, cx| SettingsView::new(config, window, cx));
        let found = |view: &mut SettingsView, query: &str| {
            view.state.set_query(query);
            view.state.page().map(|page| page.id().to_string())
        };
        let first = view.update(cx, |view, _| found(view, "zyx"));
        assert_eq!(first.as_deref(), Some("providers"));
        let backend = backend.with_records(AGENT_RECORDS, listed("Wvu"));
        backend.notify(&Change::Records(AGENT_RECORDS.to_owned()));
        cx.run_until_parked();
        let later = view.update(cx, |view, _| found(view, "wvu"));
        assert_eq!(later.as_deref(), Some("providers"));
        assert_eq!(view.update(cx, |view, _| found(view, "zyx")), None);
    }

    #[gpui::test]
    fn an_open_extension_that_is_uninstalled_anywhere_leaves_all_extensions_open(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        let backend = FakeBackend::new(Snapshot::new(Values::default()));
        let git = || ExtensionSpec::new("git", "Git");
        let both = [git(), ExtensionSpec::new("dw", "Workflows")];
        let settings: Rc<FakeBackend> = Rc::new(backend.clone());
        let config = ViewConfig::new(
            schema_with_extensions(&both).unwrap(),
            settings,
            Rc::new(backend.clone()),
        )
        .page(PageId::from("extension-dw"))
        .schemas(Rc::new(move || schema_with_extensions(&[git()]).ok()));
        let (view, cx) = cx.add_window_view(|window, cx| SettingsView::new(config, window, cx));
        let open = |view: &mut SettingsView, _: &mut gpui::Context<'_, SettingsView>| {
            view.state.page().map(|page| page.id().to_string())
        };
        assert_eq!(view.update(cx, open).as_deref(), Some("extension-dw"));
        backend.notify(&Change::Extensions);
        cx.run_until_parked();
        assert_eq!(view.update(cx, open).as_deref(), Some("extensions"));
    }
}
