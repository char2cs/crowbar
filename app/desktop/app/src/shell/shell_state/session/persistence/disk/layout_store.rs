use std::path::{Path, PathBuf};
use std::sync::Arc;
use std::time::UNIX_EPOCH;

use layout::{Layout, Restored};

use crate::error::{Error, Result};
use crate::shell::ports::device::clock::Clock;
use crate::shell::shell_state::session::persistence::disk::layout_files::LayoutFiles;
use crate::shell::shell_state::session::persistence::disk::loaded_layout::LoadedLayout;
use crate::shell::shell_state::session::persistence::disk::saved_reviews;
use crate::shell::shell_state::session::persistence::save::layout_snapshot::LayoutSnapshot;
use crate::system::adapters::desktop::system_clock::SystemClock;
use crate::system::adapters::storage::disk_files::DiskFiles;

#[derive(Debug, Clone)]
pub(crate) struct LayoutStore {
    path: PathBuf,
    files: Arc<dyn LayoutFiles>,
    clock: Arc<dyn Clock>,
}

impl LayoutStore {
    pub(crate) fn new(
        path: PathBuf,
        files: Arc<dyn LayoutFiles>,
        clock: Arc<dyn Clock>,
    ) -> Self {
        Self { path, files, clock }
    }

    pub(crate) fn on_disk(path: PathBuf) -> Self {
        Self::new(
            path,
            Arc::new(DiskFiles::default()),
            Arc::new(SystemClock::default()),
        )
    }

    pub(super) fn load(&self) -> Result<Restored> {
        let text = match self.files.read(&self.path) {
            Ok(text) => text,
            Err(source) if source.kind() == std::io::ErrorKind::NotFound => {
                return Ok(Restored::default());
            },
            Err(source) => return Err(Error::Read(self.path.clone(), source)),
        };
        let parsed = saved_reviews::as_git_tabs(text.as_bytes())
            .map_err(|source| layout::Error::Unreadable(source.to_string()))
            .and_then(|stored| layout::load(&stored));
        parsed.map_err(|source| Error::Parse(self.path.clone(), source))
    }

    pub(crate) fn load_or_quarantine(&self) -> Result<LoadedLayout> {
        match self.load() {
            Ok(restored) => Ok(restored.into()),
            Err(Error::Parse(path, error)) => Ok(self.start_fresh(&path, &error)),
            Err(other) => Err(other),
        }
    }

    fn start_fresh(
        &self,
        path: &Path,
        error: &layout::Error,
    ) -> LoadedLayout {
        tracing::error!(%error, path = %path.display(), "the saved layout is unreadable");
        LoadedLayout {
            layout: Layout::default(),
            dropped: Vec::new(),
            closed: Vec::new(),
            quarantined: self.quarantine(),
            unread: true,
        }
    }

    fn quarantine(&self) -> Option<PathBuf> {
        let stamp = self
            .clock
            .wall()
            .duration_since(UNIX_EPOCH)
            .map_or(0, |elapsed| elapsed.as_secs());
        let mut aside = self.path.clone().into_os_string();
        aside.push(format!(".bad-{stamp}"));
        let aside = PathBuf::from(aside);
        self.files
            .rename(&self.path, &aside)
            .inspect_err(|error| {
                tracing::error!(%error, "could not set the unreadable layout aside");
            })
            .ok()
            .map(|()| aside)
    }

    pub(super) fn save(
        &self,
        snapshot: &LayoutSnapshot,
    ) -> Result<()> {
        let closed = snapshot.closed.iter().filter_map(|item| {
            let value = serde_json::to_value(item);
            value
                .inspect_err(|error| tracing::warn!(%error, "a closed tab was not saved"))
                .ok()
        });
        let closed: Vec<serde_json::Value> = closed.collect();
        let bytes = layout::store(&snapshot.layout, &closed)
            .map_err(|source| Error::Parse(self.path.clone(), source))?;
        self.files
            .write(&self.path, &bytes)
            .map_err(|source| Error::Write(self.path.clone(), source))
    }
}

#[cfg(test)]
mod tests {
    use layout::{Command, TabId};

    use super::*;
    use crate::system::test_support::{FixedClock, MemoryFiles};

    const PATH: &str = "/state/layout.json";
    const CORRUPT: &str = "{ not json";
    const ASIDE: &str = "/state/layout.json.bad-42";
    const LONE_EDITOR: &str = r#"{"version":4,"shown":{"":1},"tabs":[{"id":1,"title":"","space":"","panes":{"e1":{"paneId":"e1","type":"core.editor","params":{"threadId":"c1"},"state":{"path":"a.rs"}}},"tree":{"node":"leaf","chat":null,"tabs":["e1"],"active":"e1","pinned":0,"editorOpen":true,"chatSelected":false},"focused":"e1"}]}"#;

    fn layout() -> Layout {
        let mut layout = Layout::default();
        layout
            .apply(Command::AddTab {
                id: TabId(1),
                title: "Chat".into(),
                space: layout::SpaceId::default(),
            })
            .unwrap();
        layout
    }

    fn store_over(files: &Arc<MemoryFiles>) -> LayoutStore {
        LayoutStore::new(
            PathBuf::from(PATH),
            Arc::<MemoryFiles>::clone(files),
            Arc::new(FixedClock::at(42)),
        )
    }

    enum Disk {
        Absent,
        Saved,
        Corrupt,
        AnotherVersion,
    }

    const NEWER: &str = r#"{"version":99,"tabs":[]}"#;

    struct Case {
        name: &'static str,
        disk: Disk,
        quarantined: Option<&'static str>,
        unread: bool,
    }

    const CASES: &[Case] = &[
        Case {
            name: "a first run starts with an empty layout",
            disk: Disk::Absent,
            quarantined: None,
            unread: false,
        },
        Case {
            name: "a healthy file is loaded as is",
            disk: Disk::Saved,
            quarantined: None,
            unread: false,
        },
        Case {
            name: "a corrupt file is set aside and the app starts empty",
            disk: Disk::Corrupt,
            quarantined: Some(ASIDE),
            unread: true,
        },
        Case {
            name: "a file of another version loads as nothing read",
            disk: Disk::AnotherVersion,
            quarantined: None,
            unread: true,
        },
    ];

    fn files_holding(disk: &Disk) -> Arc<MemoryFiles> {
        let files = Arc::new(MemoryFiles::default());
        match disk {
            Disk::Absent => {},
            Disk::Saved => store_over(&files).save(&layout().into()).unwrap(),
            Disk::Corrupt => files.seed(Path::new(PATH), CORRUPT),
            Disk::AnotherVersion => files.seed(Path::new(PATH), NEWER),
        }
        files
    }

    fn expected_layout(disk: &Disk) -> Layout {
        match disk {
            Disk::Saved => layout(),
            Disk::Absent | Disk::Corrupt | Disk::AnotherVersion => Layout::default(),
        }
    }

    #[test]
    fn loading_at_startup_never_loses_the_user_a_layout() {
        for case in CASES {
            let files = files_holding(&case.disk);
            let loaded = store_over(&files).load_or_quarantine().unwrap();
            assert_eq!(loaded.layout, expected_layout(&case.disk), "{}", case.name);
            let aside = case.quarantined.map(PathBuf::from);
            assert_eq!(loaded.quarantined, aside, "{}: set aside", case.name);
            assert_eq!(loaded.unread, case.unread, "{}: unread", case.name);
            let kept = aside.and_then(|path| files.text(&path));
            let expected = case.quarantined.map(|_| CORRUPT);
            assert_eq!(kept.as_deref(), expected, "{}: contents kept", case.name);
        }
    }

    #[test]
    fn a_saved_layout_loads_back() {
        let files = Arc::new(MemoryFiles::default());
        let store = store_over(&files);
        store.save(&layout().into()).unwrap();
        let loaded = store.load().unwrap();
        assert_eq!(loaded.layout(), &layout(), "round trip");
        assert_eq!(files.names(), [PathBuf::from(PATH)], "only the document");
    }

    #[test]
    fn a_pane_that_no_longer_stands_is_reported_with_the_layout_it_left() {
        let files = Arc::new(MemoryFiles::default());
        files.seed(Path::new(PATH), LONE_EDITOR);
        let loaded = store_over(&files).load_or_quarantine().unwrap();
        let dropped: Vec<&str> = loaded.dropped.iter().map(|p| p.pane_id.as_str()).collect();
        assert_eq!((dropped, loaded.layout.pane_count()), (vec!["e1"], 0));
    }

    #[test]
    fn a_corrupt_file_is_an_error_not_an_empty_layout() {
        let files = Arc::new(MemoryFiles::default());
        files.seed(Path::new(PATH), CORRUPT);
        assert!(
            matches!(store_over(&files).load(), Err(Error::Parse(..))),
            "refused"
        );
    }

    #[test]
    fn a_refused_write_is_a_write_error() {
        let files = Arc::new(MemoryFiles::refusing_writes());
        let saved = store_over(&files).save(&layout().into());
        assert!(matches!(saved, Err(Error::Write(..))), "{saved:?}");
    }
}
