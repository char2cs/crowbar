use std::rc::Rc;

use settings::{
    Client, Confirm, EngineHost, ExtensionSpec, FakeBackend, Line, Record, RecordAction, Records,
    SettingKind, SettingSpec, Snapshot, Tone, Values, schema_with_extensions,
};
use sheet::{Alert, Answer, Control, Page, Request, Row, Settings, Sheet, Value};

use crate::phone::panel::settings::opening::Opening;
use crate::phone::panel::settings::settings_event::SettingsEvent;
use crate::phone::panel::settings::settings_panel::SettingsPanel;
use crate::phone::panel::settings::settings_source::SettingsSource;
use crate::phone::shown::test_support::spoken::Spoken;

const HOSTS: [(&str, &str); 2] = [("studio", "Studio"), ("box", "Build box")];

pub(crate) struct Room {
    pub(crate) backend: FakeBackend,
    pub(crate) panel: SettingsPanel,
    spoken: Rc<Spoken>,
}

pub(crate) fn values() -> Values {
    Values::default().with("defaultPermissionLevel", "guarded")
}

pub(crate) fn backend_with(values: Values) -> FakeBackend {
    let fonts = ["CalSansUI", "Instrument Serif"].map(|name| settings::Choice::new(name, name));
    let snapshot = Snapshot::new(values)
        .with_engine_hosts(HOSTS.map(engine_host).into(), "studio")
        .with_choices("fonts", fonts.into());
    FakeBackend::new(snapshot).with_records("hosts", Records::Ready(vec![host()]))
}

fn engine_host((id, name): (&str, &str)) -> EngineHost {
    EngineHost {
        id: id.into(),
        name: name.into(),
    }
}

pub(crate) fn backend_of(hosts: &[&str]) -> FakeBackend {
    let known = HOSTS.into_iter().filter(|(id, _)| hosts.contains(id));
    let snapshot =
        Snapshot::new(values()).with_engine_hosts(known.map(engine_host).collect(), "studio");
    FakeBackend::new(snapshot)
}

pub(crate) fn with_a_session() -> FakeBackend {
    let confirm = Confirm::new("Kill the agent?", "Its work stops.", "Kill");
    let session = Record::new("chat", "Ship it")
        .action(RecordAction::text("kill", "Kill").confirm(confirm))
        .action(RecordAction::text("show", "Show"));
    backend().with_records("sessions", Records::Ready(vec![session]))
}

pub(crate) fn backend() -> FakeBackend {
    backend_with(values())
}

fn host() -> Record {
    Record::new("studio", "Studio")
        .icon("cloud")
        .status(Tone::Success)
        .line(Line::plain("studio.local:3737").mono())
}

pub(crate) fn extensions() -> [ExtensionSpec; 3] {
    let git = ExtensionSpec::new("git", "Git");
    [extension(), git, ExtensionSpec::new("flows", "Flows")]
}

fn extension() -> ExtensionSpec {
    let compact = SettingSpec::new(
        "notes.compact",
        "Compact badges",
        SettingKind::Boolean,
        settings::Value::Bool(false),
    );
    ExtensionSpec::new("notes", "Notes")
        .setting(compact)
        .settings_page("settings.html")
}

pub(crate) fn source(backend: FakeBackend) -> SettingsSource {
    let shared = Rc::new(backend);
    SettingsSource {
        settings: Rc::clone(&shared) as _,
        records: shared,
        schema: Rc::new(|| schema_with_extensions(&extensions())),
        renderer: gpui::SvgRenderer::new(std::sync::Arc::new(())),
    }
}

impl Room {
    pub(crate) fn open(backend: FakeBackend) -> Self {
        Self::open_on(Client::Touch { shortcuts: vec![] }, backend)
    }

    pub(crate) fn open_on(
        client: Client,
        backend: FakeBackend,
    ) -> Self {
        let source = source(backend.clone());
        Self::open_with((client, source), backend)
    }

    pub(crate) fn open_from(source: SettingsSource) -> Self {
        let client = Client::Touch { shortcuts: vec![] };
        Self::open_with((client, source), backend())
    }

    fn open_with(
        (client, source): (Client, SettingsSource),
        backend: FakeBackend,
    ) -> Self {
        let spoken = Rc::new(Spoken::default());
        let mut panel = SettingsPanel::new(source, Rc::clone(&spoken) as _);
        panel.open(Opening {
            host: Some("studio".into()),
            client,
            page: None,
        });
        Self {
            backend,
            panel,
            spoken,
        }
    }

    pub(crate) fn sheet(&self) -> Settings {
        let shown = self.spoken.last(|said| match said {
            Request::Show { sheet, .. } | Request::Change { sheet, .. } => Some(sheet.clone()),
            _ => None,
        });
        match shown {
            Some(Sheet::Settings(settings)) => settings,
            other => panic!("the settings sheet, not {other:?}"),
        }
    }

    pub(crate) fn page(&self) -> Page {
        self.sheet().pages.last().expect("a page").clone()
    }

    pub(crate) fn rows(&self) -> Vec<Row> {
        let sections = self.page().sections.into_iter();
        sections.flat_map(|section| section.rows).collect()
    }

    pub(crate) fn row(
        &self,
        id: &str,
    ) -> Row {
        let mut rows = self.rows().into_iter();
        rows.find(|row| row.id == id).expect(id)
    }

    pub(crate) fn press(
        &mut self,
        id: &str,
    ) -> Option<SettingsEvent> {
        self.panel.hear(&Answer::Press { id: id.into() })
    }

    pub(crate) fn set(
        &mut self,
        id: &str,
        value: Value,
    ) -> Option<SettingsEvent> {
        self.panel.hear(&Answer::Set {
            id: id.into(),
            value,
        })
    }

    pub(crate) fn alert(&self) -> Option<Alert> {
        self.spoken.last(|said| match said {
            Request::Alert(alert) => Some(alert.clone()),
            _ => None,
        })
    }

    pub(crate) fn answer(
        &mut self,
        button: &str,
    ) -> Option<SettingsEvent> {
        let alert = self.alert().expect("a question").id;
        self.panel.hear(&Answer::PressButton {
            alert,
            button: button.into(),
            text: None,
        })
    }

    pub(crate) fn is_closed(&self) -> bool {
        let last = self.spoken.last(|said| match said {
            Request::Close { .. } => Some(true),
            Request::Show { .. } => Some(false),
            _ => None,
        });
        last == Some(true)
    }

    pub(crate) fn times_said(&self) -> usize {
        self.spoken.count()
    }
}

pub(crate) fn kind_of(control: &Control) -> &'static str {
    match control {
        Control::Switch { .. } => "switch",
        Control::Select { .. } => "select",
        Control::Segmented { .. } => "segmented",
        Control::Number { .. } => "number",
        Control::Text { .. } => "text",
        Control::Texts { .. } => "texts",
        Control::Readout { .. } => "readout",
        Control::Button { .. } => "button",
        Control::Open { .. } => "open",
    }
}
