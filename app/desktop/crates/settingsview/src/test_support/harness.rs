use std::cell::Cell;
use std::rc::Rc;

use gpui::{
    AnyWindowHandle, AppContext as _, Context, Entity, IntoElement, ParentElement as _, Render,
    Styled as _, TestAppContext, VisualTestContext, Window, div,
};
use settings::{
    AGENT_RECORDS, DESCRIPTOR_RECORDS, FakeBackend, HOST_RECORDS, PageId, Record, RecordFlag,
    Records, Row, SESSION_RECORDS, Snapshot, Values, default_schema,
};

use crate::intent::Intent;
use crate::intent::Runner as _;
use crate::settings_view::SettingsView;
use crate::settings_view::ViewConfig;

pub(crate) struct Harness {
    pub(crate) view: Entity<SettingsView>,
    pub(crate) backend: FakeBackend,
    pub(crate) closed: Rc<Cell<u32>>,
}

pub(crate) fn backend() -> FakeBackend {
    let agent = Record::new("claude", "Claude Code")
        .flag(RecordFlag::new("enabled", "Enabled").on())
        .movable();
    let second = Record::new("codex", "Codex")
        .flag(RecordFlag::new("enabled", "Enabled"))
        .movable();
    FakeBackend::new(Snapshot::new(Values::default()).with_capability("browser.clearData"))
        .with_records(AGENT_RECORDS, Records::Ready(vec![agent, second]))
        .with_records(DESCRIPTOR_RECORDS, Records::Loading)
        .with_records(SESSION_RECORDS, Records::Failed)
        .with_records(HOST_RECORDS, Records::Ready(Vec::new()))
}

fn config(
    page: &str,
    backend: &FakeBackend,
    closed: &Rc<Cell<u32>>,
) -> ViewConfig {
    let counter = Rc::clone(closed);
    ViewConfig::new(
        default_schema().unwrap(),
        Rc::new(backend.clone()),
        Rc::new(backend.clone()),
    )
    .page(PageId::from(page))
    .on_close(move |_, _| counter.set(counter.get() + 1))
}

struct Layers {
    view: Entity<SettingsView>,
}

impl Render for Layers {
    fn render(
        &mut self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let view = self.view.clone();
        div()
            .size_full()
            .child(ui::Portal::cover("layers", move |_, _| view.clone()).float(ui::Float::Modal))
    }
}

pub(crate) fn open_floating(
    cx: &mut TestAppContext,
    page: &str,
) -> (Harness, VisualTestContext) {
    cx.update(|cx| {
        ui::init(cx).unwrap();
        ui::testing::open_float_windows(cx);
        cx.bind_keys(crate::bindings());
    });
    let backend = backend();
    let closed = Rc::new(Cell::new(0));
    let config = config(page, &backend, &closed);
    let window = cx.add_window(|window, cx| Layers {
        view: cx.new(|cx| SettingsView::new(config, window, cx)),
    });
    let view = window
        .update(cx, |layers, _, _| layers.view.clone())
        .unwrap();
    let owner: AnyWindowHandle = window.into();
    cx.run_until_parked();
    let harness = Harness {
        view,
        backend,
        closed,
    };
    (harness, VisualTestContext::from_window(owner, cx))
}

pub(crate) fn open<'a>(
    cx: &'a mut TestAppContext,
    page: &str,
) -> (Harness, &'a mut VisualTestContext) {
    cx.update(|cx| {
        ui::init(cx).unwrap();
        cx.bind_keys(crate::bindings());
    });
    let backend = backend();
    let closed = Rc::new(Cell::new(0));
    let counter = Rc::clone(&closed);
    let config = ViewConfig::new(
        default_schema().unwrap(),
        Rc::new(backend.clone()),
        Rc::new(backend.clone()),
    )
    .page(PageId::from(page))
    .on_close(move |_, _| counter.set(counter.get() + 1));
    let (view, cx) = cx.add_window_view(|window, cx| SettingsView::new(config, window, cx));
    cx.run_until_parked();
    (
        Harness {
            view,
            backend,
            closed,
        },
        cx,
    )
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
