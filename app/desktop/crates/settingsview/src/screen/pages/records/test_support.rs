#![cfg(test)]

use std::rc::Rc;

use gpui::{Entity, TestAppContext, VisualTestContext};
use settings::{
    EXTENSION_RECORDS, ExtensionSpec, FakeBackend, PageId, Record, Records, Snapshot, Values,
    schema_with_extensions,
};

use crate::settings_view::{SettingsView, ViewConfig};
use crate::webview_host::WebviewHost;

pub(crate) fn open_extensions<'a>(
    cx: &'a mut TestAppContext,
    page: &str,
    listed: Vec<Record>,
) -> (Entity<SettingsView>, &'a mut VisualTestContext) {
    open_with_lists(cx, page, vec![(EXTENSION_RECORDS, listed)])
}

pub(crate) fn open_with_lists<'a>(
    cx: &'a mut TestAppContext,
    page: &str,
    lists: Vec<(&str, Vec<Record>)>,
) -> (Entity<SettingsView>, &'a mut VisualTestContext) {
    open_hosted(cx, page, lists, None)
}

pub(crate) fn open_hosted<'a>(
    cx: &'a mut TestAppContext,
    page: &str,
    lists: Vec<(&str, Vec<Record>)>,
    host: Option<Rc<dyn WebviewHost>>,
) -> (Entity<SettingsView>, &'a mut VisualTestContext) {
    cx.update(|cx| {
        ui::init(cx).unwrap();
        cx.bind_keys(crate::bindings());
    });
    let backend = lists.into_iter().fold(
        FakeBackend::new(Snapshot::new(Values::default())),
        |backend, (source, listed)| backend.with_records(source, Records::Ready(listed)),
    );
    let specs = [
        ExtensionSpec::new("git", "Git"),
        ExtensionSpec::new("dw", "Deterministic Workflows").settings_page("ui/index.html#settings"),
    ];
    let mut config = ViewConfig::new(
        schema_with_extensions(&specs).unwrap(),
        Rc::new(backend.clone()),
        Rc::new(backend),
    )
    .page(PageId::from(page));
    if let Some(host) = host {
        config = config.webviews(host);
    }
    let (view, cx) = cx.add_window_view(|window, cx| SettingsView::new(config, window, cx));
    cx.run_until_parked();
    (view, cx)
}
