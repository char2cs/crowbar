use std::cell::RefCell;
use std::path::PathBuf;
use std::rc::Rc;
use std::sync::Arc;
use std::sync::atomic::{AtomicUsize, Ordering};

use sidebar::{Command, Error, Sink};
use store::{Fetching, FileDone, FileError, Overwrite, TemplateOutcome};

use crate::FolderWork;
use crate::test_support::folder::TestFolder;

type Fetch = (String, FileDone<Vec<u8>>);

pub(crate) struct TestWork {
    pub(crate) folder: Rc<TestFolder>,
    orders: RefCell<Vec<Command>>,
    listed: RefCell<Option<Vec<String>>>,
    made: RefCell<Vec<String>>,
    sent: RefCell<Vec<String>>,
    fetched: RefCell<Vec<Fetch>>,
    stopped: Arc<AtomicUsize>,
    kept: RefCell<Vec<String>>,
    refusal: RefCell<Option<String>>,
}

impl TestWork {
    pub(crate) fn within(folder: Rc<TestFolder>) -> Self {
        Self {
            folder,
            orders: RefCell::default(),
            listed: RefCell::default(),
            made: RefCell::default(),
            sent: RefCell::default(),
            fetched: RefCell::default(),
            stopped: Arc::default(),
            kept: RefCell::default(),
            refusal: RefCell::default(),
        }
    }

    pub(crate) fn lists(
        &self,
        files: Vec<String>,
    ) {
        *self.listed.borrow_mut() = Some(files);
    }

    pub(crate) fn refuses(
        &self,
        reason: &str,
    ) {
        *self.refusal.borrow_mut() = Some(reason.to_owned());
    }

    pub(crate) fn orders(&self) -> Vec<Command> {
        self.orders.borrow().clone()
    }

    pub(crate) fn templates(&self) -> Vec<String> {
        self.made.borrow().clone()
    }

    pub(crate) fn uploads(&self) -> Vec<String> {
        self.sent.borrow().clone()
    }

    pub(crate) fn brings(
        &self,
        path: &str,
        content: Result<&[u8], &str>,
    ) {
        let mut asked = self.fetched.borrow_mut();
        let at = asked.iter().position(|(wanted, _)| wanted == path);
        let (_, done) = asked.remove(at.expect("it was asked for"));
        let failed = |reason: &str| FileError::NoFileName(reason.into());
        done(content.map(<[u8]>::to_vec).map_err(failed));
    }

    pub(crate) fn fetches(&self) -> usize {
        self.fetched.borrow().len()
    }

    pub(crate) fn stopped(&self) -> usize {
        self.stopped.load(Ordering::Relaxed)
    }

    pub(crate) fn kept(&self) -> Vec<String> {
        self.kept.borrow().clone()
    }

    fn allowed(&self) -> Result<(), Error> {
        let refusal = self.refusal.borrow().clone();
        refusal.map_or(Ok(()), |reason| Err(Error::Refused { reason }))
    }
}

impl Sink for TestWork {
    fn dispatch(
        &self,
        command: Command,
    ) -> Result<(), Error> {
        if let Command::ToggleDirectory(path) = command {
            self.folder.toggle(path);
            return Ok(());
        }
        self.orders.borrow_mut().push(command);
        self.allowed()
    }
}

impl FolderWork for TestWork {
    fn list_files(
        &self,
        folder: &str,
        done: FileDone<Vec<String>>,
    ) -> Result<(), Error> {
        self.allowed()?;
        let listed = self.listed.borrow().clone();
        done(listed.ok_or_else(|| FileError::NoFileName(folder.into())));
        Ok(())
    }

    fn create_env_template(
        &self,
        (source, target): (&str, &str),
        overwrite: Overwrite,
        done: FileDone<TemplateOutcome>,
    ) -> Result<(), Error> {
        let target = target.to_owned();
        let (said, outcome) = match overwrite {
            Overwrite::Ask => ("", TemplateOutcome::Exists(target.clone())),
            Overwrite::Replace => (", replaced", TemplateOutcome::Created(target.clone())),
        };
        let made = format!("{source} > {target}{said}");
        self.made.borrow_mut().push(made);
        done(Ok(outcome));
        Ok(())
    }

    fn read_file(
        &self,
        path: &str,
        done: FileDone<Vec<u8>>,
    ) -> Result<Fetching, Error> {
        self.fetched.borrow_mut().push((path.to_owned(), done));
        let stopped = Arc::clone(&self.stopped);
        let stop = move || {
            stopped.fetch_add(1, Ordering::Relaxed);
        };
        Ok(Fetching::stopped_by(stop))
    }

    fn keep_alone(
        &self,
        copy: PathBuf,
        bytes: Vec<u8>,
        done: FileDone<PathBuf>,
    ) {
        let kept = format!("{} = {bytes:?}", copy.display());
        self.kept.borrow_mut().push(kept);
        done(Ok(copy));
    }

    fn upload_files(
        &self,
        folder: &str,
        files: Vec<PathBuf>,
        done: FileDone<Vec<String>>,
    ) -> Result<(), Error> {
        let sent = files
            .iter()
            .map(|file| format!("{folder} < {}", file.display()));
        self.sent.borrow_mut().extend(sent);
        done(Ok(Vec::new()));
        Ok(())
    }
}
