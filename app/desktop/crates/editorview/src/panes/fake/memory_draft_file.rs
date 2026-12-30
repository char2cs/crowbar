use std::cell::{Cell, RefCell};
use std::rc::Rc;

#[derive(Debug, Default, Clone)]
pub struct MemoryDraftFile(Rc<RefCell<Option<String>>>, Rc<Cell<bool>>);

impl MemoryDraftFile {
    pub fn refuse_writes(&self) {
        self.1.set(true);
    }
}

impl editor::DraftFile for MemoryDraftFile {
    fn read(&self) -> std::io::Result<Option<String>> {
        Ok(self.0.borrow().clone())
    }

    fn write(
        &self,
        text: &str,
    ) -> std::io::Result<()> {
        if self.1.get() {
            return Err(std::io::ErrorKind::StorageFull.into());
        }
        *self.0.borrow_mut() = Some(text.to_owned());
        Ok(())
    }
}

pub fn memory_drafts(file: &MemoryDraftFile) -> editor::Drafts {
    editor::Drafts::open(Box::new(file.clone())).0
}

#[cfg(test)]
mod tests {
    use editor::DraftFile as _;

    use super::*;

    #[test]
    fn drafts_are_kept_until_the_disk_is_full() {
        let file = MemoryDraftFile::default();
        file.write("typed").unwrap();
        file.refuse_writes();
        assert!(file.write("more").is_err());
        assert_eq!(file.read().unwrap().as_deref(), Some("typed"));
    }
}
