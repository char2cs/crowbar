use std::cell::RefCell;
use std::path::PathBuf;
use std::rc::Rc;

use sidebar::{Command, Error, Sink};
use store::{FileDone, FileError, Overwrite, TemplateOutcome};

use crate::FolderWork;
use crate::test_support::folder::TestFolder;

pub(crate) struct TestWork {
    pub(crate) folder: Rc<TestFolder>,
    orders: RefCell<Vec<Command>>,
    listed: RefCell<Option<Vec<String>>>,
    made: RefCell<Vec<String>>,
    sent: RefCell<Vec<String>>,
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
