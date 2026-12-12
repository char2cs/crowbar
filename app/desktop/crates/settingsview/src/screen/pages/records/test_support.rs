#![cfg(test)]

use std::rc::Rc;

use gpui::{Entity, TestAppContext, VisualTestContext};
use settings::{
    EXTENSION_RECORDS, ExtensionSpec, FakeBackend, PageId, Record, Records, Snapshot, Values,
    schema_with_extensions,
};

use crate::settings_view::{SettingsView, ViewConfig};

pub(crate) fn open_extensions<'a>(
    cx: &'a mut TestAppContext,
    page: &str,
    listed: Vec<Record>,
) -> (Entity<SettingsView>, &'a mut VisualTestContext) {
    cx.update(|cx| {
        ui::init(cx).unwrap();
        cx.bind_keys(crate::bindings());
    });
    let backend = FakeBackend::new(Snapshot::new(Values::default()))
        .with_records(EXTENSION_RECORDS, Records::Ready(listed));
    let specs = [
        ExtensionSpec::new("git", "Git"),
        ExtensionSpec::new("dw", "Deterministic Workflows").settings_page("ui/index.html#settings"),
    ];
    let config = ViewConfig::new(
        schema_with_extensions(&specs).unwrap(),
        Rc::new(backend.clone()),
        Rc::new(backend),
    )
    .page(PageId::from(page));
    let (view, cx) = cx.add_window_view(|window, cx| SettingsView::new(config, window, cx));
    cx.run_until_parked();
    (view, cx)
}
