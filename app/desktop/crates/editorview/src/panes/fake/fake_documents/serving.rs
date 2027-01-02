use std::collections::VecDeque;

use protocol::DocumentPath;
use store::{DocumentText, FileDone, FileError};

use crate::panes::documents::document_source::DocumentSource;
use crate::panes::fake::fake_documents::FakeDocuments;
use crate::panes::fake::fake_documents::held::Held;

const CHANGED: u16 = 409;
const GONE: u16 = 404;

impl FakeDocuments {
    pub fn hold_writes(&self) {
        self.held.borrow_mut().get_or_insert_default();
    }

    pub fn finish_write(
        &self,
        status: Result<(), u16>,
    ) {
        let Some(held) = self.next_held() else {
            return;
        };
        if let (Err(_), Some(before)) = (status, held.before) {
            self.files.borrow_mut().insert(held.path, before);
        }
        (held.done)(status.map(|()| held.version).map_err(refused));
    }

    pub fn lose_answer(&self) {
        if let Some(held) = self.next_held() {
            (held.done)(Err(lost()));
        }
    }

    pub fn lose_write(&self) {
        let Some(held) = self.next_held() else {
            return;
        };
        if let Some(before) = held.before {
            self.files.borrow_mut().insert(held.path, before);
        }
        (held.done)(Err(lost()));
    }

    fn next_held(&self) -> Option<Held> {
        let mut writes = self.held.borrow_mut();
        let held = writes.as_mut().and_then(VecDeque::pop_front);
        assert!(
            held.is_some(),
            "no write is held: hold the writes and save first"
        );
        held
    }

    pub fn answer_writes(&self) {
        self.held.borrow_mut().take();
    }
}

impl DocumentSource for FakeDocuments {
    fn read(
        &self,
        chat: &str,
        file: &DocumentPath,
        done: FileDone<DocumentText>,
    ) -> Result<(), store::Error> {
        if !self.knows(chat) {
            return Err(store::Error::Stream(format!("chat {chat} is not loaded")));
        }
        self.reads.borrow_mut().push(file.as_str().to_owned());
        let answer = self
            .files
            .borrow()
            .get(file.as_str())
            .cloned()
            .unwrap_or(Err(GONE));
        let read = answer.map(|text| DocumentText {
            version: Some(Self::version_of(&text)),
            text,
        });
        done(read.map_err(refused));
        Ok(())
    }

    fn write(
        &self,
        (chat, file): (&str, &DocumentPath),
        (text, base): (&str, Option<&str>),
        done: FileDone<Option<String>>,
    ) -> Result<(), store::Error> {
        if self.has_departed(chat) {
            return Err(store::Error::ThreadGone);
        }
        let path = file.as_str().to_owned();
        self.bases.borrow_mut().push(base.map(str::to_owned));
        let on_disk = self.files.borrow().get(&path).cloned();
        let on_disk = on_disk
            .and_then(Result::ok)
            .map(|disk| Self::version_of(&disk));
        if base.is_some() && base != on_disk.as_deref() {
            done(Err(refused(CHANGED)));
            return Ok(());
        }
        self.writes
            .borrow_mut()
            .push((path.clone(), text.to_owned()));
        let before = self
            .files
            .borrow_mut()
            .insert(path.clone(), Ok(text.to_owned()));
        let version = Some(Self::version_of(text));
        match self.held.borrow_mut().as_mut() {
            Some(held) => held.push_back(Held {
                done,
                version,
                path,
                before,
            }),
            None => done(Ok(version)),
        }
        Ok(())
    }
}

fn lost() -> FileError {
    FileError::Daemon(store::Error::Daemon(daemonapi::Error::Request {
        path: "/v1/documents/content".into(),
        source: protocol::Error::Interrupted,
    }))
}

fn refused(status: u16) -> FileError {
    FileError::Daemon(store::Error::Daemon(daemonapi::Error::Refused {
        path: "/v1/documents/content".into(),
        status,
        code: (status == CHANGED).then(|| "document_changed".into()),
        message: "refused".into(),
        data: Box::default(),
    }))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_write_over_another_version_is_refused_and_a_held_one_waits() {
        let documents = FakeDocuments::default();
        documents.holding("a.rs", "old");
        let file = DocumentPath::new("a.rs").unwrap();
        let (ended, ends) = async_channel::unbounded();
        let write = |base: &str| {
            let ended = ended.clone();
            let done = move |end: Result<_, _>| ended.try_send(end.is_ok()).unwrap();
            documents
                .write(("c1", &file), ("new", Some(base)), Box::new(done))
                .unwrap();
        };
        write("v:other");
        assert!(!ends.try_recv().unwrap(), "another version");
        documents.hold_writes();
        write("v:old");
        assert!(ends.try_recv().is_err(), "held");
        documents.finish_write(Ok(()));
        assert!(ends.try_recv().unwrap(), "written");
    }

    #[test]
    #[should_panic(expected = "no write is held")]
    fn finishing_a_write_that_nobody_held_stops_the_test() {
        FakeDocuments::default().finish_write(Ok(()));
    }
}
