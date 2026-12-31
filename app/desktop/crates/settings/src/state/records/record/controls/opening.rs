use crate::schema::PageId;
use crate::state::records::Record;

impl Record {
    #[must_use]
    pub fn opening(
        mut self,
        page: PageId,
    ) -> Self {
        self.opens = Some(page);
        self
    }

    #[must_use]
    pub fn opens(&self) -> Option<&PageId> {
        self.opens.as_ref()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_record_opens_the_page_it_was_given() {
        let record = Record::new("dw", "Worktrees");
        assert!(record.opens().is_none());
        let page = PageId::of_extension("dw");
        assert_eq!(record.opening(page.clone()).opens(), Some(&page));
    }
}
