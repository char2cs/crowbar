#![cfg(test)]

use std::rc::Rc;

use gpui::{Entity, TestAppContext, VisualTestContext};
use settings::{
    EXTENSION_RECORDS, EngineHost, ExtensionSpec, FakeBackend, PageId, Record, Records, Snapshot,
    Values, schema_with_extensions,
};

use crate::interaction::WebviewHost;
use crate::settings_view::{SettingsView, ViewConfig};
use crate::test_support::Harness;

type Backed = (FakeBackend, Option<Rc<dyn WebviewHost>>);

pub(crate) fn extension_backend(lists: Vec<(&str, Vec<Record>)>) -> FakeBackend {
    let host = |id: &str| EngineHost {
        id: id.to_owned(),
        name: id.to_owned(),
    };
    let snapshot =
        Snapshot::new(Values::default()).with_engine_hosts(vec![host("local"), host("box")], "box");
    lists
        .into_iter()
        .fold(FakeBackend::new(snapshot), |backend, (source, listed)| {
            backend.with_records(source, Records::Ready(listed))
        })
}

pub(crate) fn open_extension_page<'a>(
    cx: &'a mut TestAppContext,
    page: &str,
    listed: Vec<Record>,
) -> (Harness, &'a mut VisualTestContext) {
    let backend = extension_backend(vec![(EXTENSION_RECORDS, listed)]);
    open_backed(cx, page, (backend, None))
}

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
    let (harness, cx) = open_backed(cx, page, (extension_backend(lists), None));
    (harness.view, cx)
}

pub(crate) fn open_backed<'a>(
    cx: &'a mut TestAppContext,
    page: &str,
    (backend, host): Backed,
) -> (Harness, &'a mut VisualTestContext) {
    cx.update(|cx| {
        ui::init(cx).unwrap();
        cx.bind_keys(crate::bindings());
    });
    let specs = [
        ExtensionSpec::new("git", "Git"),
        ExtensionSpec::new("dw", "Deterministic Workflows").settings_page("ui/index.html#settings"),
    ];
    let mut config = ViewConfig::new(
        schema_with_extensions(&specs).unwrap(),
        Rc::new(backend.clone()),
        Rc::new(backend.clone()),
    )
    .page(PageId::from(page));
    if let Some(host) = host {
        config = config.webviews(host);
    }
    let (view, cx) = cx.add_window_view(|window, cx| SettingsView::new(config, window, cx));
    cx.run_until_parked();
    (Harness { view, backend }, cx)
}
