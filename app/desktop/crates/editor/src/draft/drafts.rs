use std::collections::BTreeMap;

use crate::Draft;

mod adapters {
    pub(crate) mod disk_draft_file;
}
pub(crate) mod draft;
mod draft_file;
pub(crate) mod sent_texts;

pub use adapters::disk_draft_file::DiskDraftFile;
pub use draft_file::DraftFile;

pub struct Drafts {
    file: Box<dyn DraftFile>,
    kept: BTreeMap<String, Draft>,
}

impl std::fmt::Debug for Drafts {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Drafts")
            .field("kept", &self.kept.len())
            .finish_non_exhaustive()
    }
}

impl Drafts {
    pub fn open(file: Box<dyn DraftFile>) -> (Self, Option<std::io::Error>) {
        let (drafts, error) = match read_all(file.as_ref()) {
            Ok(drafts) => (drafts, None),
            Err(error) => (Vec::new(), Some(error)),
        };
        let kept = drafts
            .into_iter()
            .map(|draft| (draft.uri.clone(), draft))
            .collect();
        (Self { file, kept }, error)
    }

    #[must_use]
    pub fn get(
        &self,
        uri: &str,
    ) -> Option<&Draft> {
        self.kept.get(uri)
    }

    pub fn keep(
        &mut self,
        draft: Draft,
    ) -> std::io::Result<()> {
        if self.kept.get(&draft.uri) == Some(&draft) {
            return Ok(());
        }
        let uri = draft.uri.clone();
        let before = self.kept.insert(uri.clone(), draft);
        let written = self.write();
        if written.is_err() {
            self.put_back((uri, before));
        }
        written
    }

    fn put_back(
        &mut self,
        (uri, before): (String, Option<Draft>),
    ) {
        match before {
            Some(before) => self.kept.insert(uri, before),
            None => self.kept.remove(&uri),
        };
    }

    pub fn keep_only(
        &mut self,
        held: &std::collections::BTreeSet<String>,
    ) -> std::io::Result<()> {
        let before = self.kept.len();
        self.kept
            .retain(|uri, draft| draft.detached || held.contains(uri));
        if self.kept.len() == before {
            return Ok(());
        }
        self.write()
    }

    pub fn detach_all(&mut self) -> std::io::Result<()> {
        if self.kept.values().all(|draft| draft.detached) {
            return Ok(());
        }
        let held = self.kept.values_mut();
        held.for_each(|draft| draft.detached = true);
        self.write()
    }

    pub fn discard(
        &mut self,
        uri: &str,
    ) -> std::io::Result<()> {
        if self.kept.remove(uri).is_none() {
            return Ok(());
        }
        self.write()
    }

    fn write(&self) -> std::io::Result<()> {
        let drafts: Vec<&Draft> = self.kept.values().collect();
        let text = serde_json::to_string(&drafts).map_err(std::io::Error::other)?;
        self.file.write(&text)
    }
}

fn read_all(file: &dyn DraftFile) -> std::io::Result<Vec<Draft>> {
    let Some(text) = file.read()? else {
        return Ok(Vec::new());
    };
    serde_json::from_str(&text).map_err(std::io::Error::other)
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::collections::BTreeSet;
    use std::rc::Rc;

    use super::*;

    #[derive(Default, Clone)]
    struct MemoryFile(Rc<RefCell<Option<String>>>);

    #[derive(Default, Clone)]
    struct FullDisk(Rc<std::cell::Cell<bool>>);

    impl DraftFile for FullDisk {
        fn read(&self) -> std::io::Result<Option<String>> {
            Ok(None)
        }

        fn write(
            &self,
            _: &str,
        ) -> std::io::Result<()> {
            let refused = self.0.get().then(|| std::io::ErrorKind::StorageFull.into());
            refused.map_or(Ok(()), Err)
        }
    }

    impl DraftFile for MemoryFile {
        fn read(&self) -> std::io::Result<Option<String>> {
            Ok(self.0.borrow().clone())
        }

        fn write(
            &self,
            text: &str,
        ) -> std::io::Result<()> {
            *self.0.borrow_mut() = Some(text.to_owned());
            Ok(())
        }
    }

    fn draft(
        uri: &str,
        text: &str,
    ) -> Draft {
        Draft {
            uri: uri.to_owned(),
            text: text.to_owned(),
            saved_text: "saved".to_owned(),
            detached: false,
            version: None,
            sent: crate::SentTexts::default(),
        }
    }

    #[test]
    fn kept_drafts_survive_a_restart_and_a_discarded_one_does_not() {
        let file = MemoryFile::default();
        let (mut drafts, error) = Drafts::open(Box::new(file.clone()));
        assert!(error.is_none(), "no file yet");
        drafts.keep(draft("a", "one")).unwrap();
        drafts.keep(draft("a", "two")).unwrap();
        drafts.keep(draft("b", "three")).unwrap();
        drafts.discard("b").unwrap();
        let (restarted, _) = Drafts::open(Box::new(file.clone()));
        assert_eq!(restarted.get("a"), Some(&draft("a", "two")));
        assert_eq!(restarted.get("b"), None);
        let mut restarted = restarted;
        restarted.keep_only(&["a".to_owned()].into()).unwrap();
        let (swept, _) = Drafts::open(Box::new(file));
        assert_eq!(swept.get("a"), Some(&draft("a", "two")), "its tab holds it");
        assert_eq!(swept.get("c"), None, "no tab holds it");
    }

    type Anew = (&'static str, fn(&mut Drafts));

    const ANEW_CASES: [Anew; 2] = [
        ("kept anew", |drafts| {
            drafts.keep(draft("a", "typed")).unwrap();
        }),
        ("discarded", |drafts| {
            drafts.discard("a").unwrap();
        }),
    ];

    #[test]
    fn a_detached_draft_outlives_every_sweep_until_it_is_kept_anew_or_discarded() {
        for (name, anew) in ANEW_CASES {
            let file = MemoryFile::default();
            let (mut drafts, _) = Drafts::open(Box::new(file.clone()));
            drafts.keep(draft("a", "one")).unwrap();
            drafts.detach_all().unwrap();
            let (mut restarted, _) = Drafts::open(Box::new(file));
            restarted.keep_only(&BTreeSet::new()).unwrap();
            assert!(restarted.get("a").is_some(), "{name}: spared");
            anew(&mut restarted);
            restarted.keep_only(&BTreeSet::new()).unwrap();
            assert_eq!(restarted.get("a"), None, "{name}");
        }
    }

    #[test]
    fn a_draft_that_was_not_written_is_not_held_and_is_written_when_kept_again() {
        let file = FullDisk::default();
        let (mut drafts, _) = Drafts::open(Box::new(file.clone()));
        drafts.keep(draft("a", "one")).unwrap();
        file.0.set(true);
        assert!(drafts.keep(draft("a", "two")).is_err(), "refused");
        assert!(drafts.keep(draft("b", "new")).is_err(), "refused");
        assert_eq!(drafts.get("a"), Some(&draft("a", "one")), "as on disk");
        assert_eq!(drafts.get("b"), None, "not on disk");
        assert!(drafts.keep(draft("a", "two")).is_err(), "tried again");
    }

    #[test]
    fn an_unreadable_file_starts_empty_and_says_why() {
        let file = MemoryFile(Rc::new(RefCell::new(Some("not json".to_owned()))));
        let (mut drafts, error) = Drafts::open(Box::new(file.clone()));
        assert!(error.is_some());
        assert_eq!(drafts.get("a"), None);
        drafts.detach_all().unwrap();
        let left = file.0.borrow().clone();
        assert_eq!(left.as_deref(), Some("not json"), "nothing to detach");
    }
}
