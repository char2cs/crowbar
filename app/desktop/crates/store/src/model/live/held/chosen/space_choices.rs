use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use std::sync::Arc;

use serde::{Deserialize, Serialize};

use crate::model::live::{Files, HostNotes, read_text};

const CHOICES_FILE: &str = "chosen-spaces.json";

#[derive(Debug, Default, Serialize, Deserialize)]
#[serde(default)]
pub(crate) struct SpaceChoices {
    #[serde(skip)]
    files: Option<Arc<dyn Files>>,
    #[serde(skip)]
    file: PathBuf,
    host: Option<String>,
    by_host: BTreeMap<String, String>,
}

fn parsed(
    files: &dyn Files,
    file: &Path,
) -> Option<SpaceChoices> {
    let text = read_text(files, file)
        .inspect_err(|error| tracing::warn!(%error, "the chosen spaces could not be read"))
        .ok()??;
    serde_json::from_str(&text)
        .inspect_err(|error| tracing::warn!(%error, "the chosen spaces are not readable JSON"))
        .ok()
}

impl SpaceChoices {
    pub(crate) fn read(
        files: Arc<dyn Files>,
        file: PathBuf,
    ) -> Self {
        let saved = parsed(files.as_ref(), &file).unwrap_or_default();
        Self {
            files: Some(files),
            file,
            ..saved
        }
    }

    pub(crate) fn beside(notes: &HostNotes) -> Self {
        Self::read(notes.files(), notes.directory().join(CHOICES_FILE))
    }

    pub(crate) fn host(&self) -> Option<&str> {
        self.host.as_deref()
    }

    pub(crate) fn on(
        &self,
        host: &str,
    ) -> Option<&str> {
        self.by_host.get(host).map(String::as_str)
    }

    pub(crate) fn show_host(
        &mut self,
        host: &str,
    ) {
        let before = self.host.replace(host.to_owned());
        if before.as_deref() != Some(host) {
            self.save();
        }
    }

    pub(crate) fn choose(
        &mut self,
        host: &str,
        space: &str,
    ) {
        let before = self.by_host.insert(host.to_owned(), space.to_owned());
        if before.as_deref() != Some(space) {
            self.save();
        }
    }

    pub(crate) fn forget(
        &mut self,
        host: &str,
    ) {
        let shown = self.host.take_if(|shown| shown == host);
        let chosen = self.by_host.remove(host);
        if shown.is_some() || chosen.is_some() {
            self.save();
        }
    }

    fn save(&self) {
        let Some(files) = &self.files else {
            return;
        };
        let written = serde_json::to_vec(self)
            .map_err(std::io::Error::other)
            .and_then(|bytes| files.write(&self.file, &bytes));
        if let Err(error) = written {
            tracing::warn!(%error, "the chosen spaces could not be saved");
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::FakeFiles;

    const FILE: &str = "/state/chosen-spaces.json";

    #[test]
    fn choices_survive_a_reload_per_host_and_a_forgotten_host_has_none() {
        let files = Arc::new(FakeFiles::default());
        let open = || SpaceChoices::read(Arc::<FakeFiles>::clone(&files), FILE.into());
        files.put(FILE, b"not json");
        let mut choices = open();
        assert_eq!(choices.host(), None, "a bad file reads as none");
        choices.choose("local", "a");
        choices.choose("box", "b");
        choices.show_host("box");
        assert_eq!(
            (open().host(), open().on("local")),
            (Some("box"), Some("a"))
        );
        choices.forget("box");
        assert_eq!((open().host(), open().on("box")), (None, None));
    }
}
