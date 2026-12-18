use std::rc::Rc;

use gpui::{Entity, TestAppContext, VisualTestContext};
use settings::{
    AGENT_RECORDS, DESCRIPTOR_RECORDS, EngineHost, FakeBackend, HOST_RECORDS, PageId, Record,
    RecordFlag, Records, Row, SESSION_RECORDS, Snapshot, Values, default_schema,
};

use crate::interaction::Intent;
use crate::interaction::Runner as _;
use crate::settings_view::SettingsView;
use crate::settings_view::ViewConfig;

pub(crate) struct Harness {
    pub(crate) view: Entity<SettingsView>,
    pub(crate) backend: FakeBackend,
}

pub(crate) fn backend() -> FakeBackend {
    let agent = Record::new("claude", "Claude Code")
        .flag(RecordFlag::new("enabled", "Enabled").on())
        .movable();
    let second = Record::new("codex", "Codex")
        .flag(RecordFlag::new("enabled", "Enabled"))
        .movable();
    let host = |id: &str, name: &str| EngineHost {
        id: id.to_owned(),
        name: name.to_owned(),
    };
    let hosts = vec![host("local", "This computer"), host("box", "box")];
    let snapshot = Snapshot::new(Values::default())
        .with_capability("browser.clearData")
        .with_engine_hosts(hosts, "box");
    FakeBackend::new(snapshot)
        .with_records(AGENT_RECORDS, Records::Ready(vec![agent, second]))
        .with_records(DESCRIPTOR_RECORDS, Records::Loading)
        .with_records(SESSION_RECORDS, Records::Failed)
        .with_records(HOST_RECORDS, Records::Ready(Vec::new()))
}

pub(crate) fn open<'a>(
    cx: &'a mut TestAppContext,
    page: &str,
) -> (Harness, &'a mut VisualTestContext) {
    open_with(cx, page, backend())
}

pub(crate) fn open_with<'a>(
    cx: &'a mut TestAppContext,
    page: &str,
    backend: FakeBackend,
) -> (Harness, &'a mut VisualTestContext) {
    cx.update(|cx| {
        ui::init(cx).unwrap();
        cx.bind_keys(crate::bindings());
    });
    let config = ViewConfig::new(
        default_schema().unwrap(),
        Rc::new(backend.clone()),
        Rc::new(backend.clone()),
    )
    .page(PageId::from(page));
    let (view, cx) = cx.add_window_view(|window, cx| SettingsView::new(config, window, cx));
    cx.run_until_parked();
    (Harness { view, backend }, cx)
}

pub(crate) fn row(key: &str) -> Row {
    default_schema()
        .unwrap()
        .rows()
        .find(|row| row.key().as_str() == key)
        .cloned()
        .unwrap()
}

pub(crate) fn run(
    harness: &Harness,
    intent: Intent,
    cx: &mut VisualTestContext,
) {
    harness
        .view
        .update_in(cx, |view, window, cx| view.run(intent, window, cx));
    cx.run_until_parked();
}

pub(crate) fn inspect<T>(
    harness: &Harness,
    cx: &mut VisualTestContext,
    read: impl FnOnce(&SettingsView) -> T,
) -> T {
    harness.view.read_with(cx, |view, _| read(view))
}
