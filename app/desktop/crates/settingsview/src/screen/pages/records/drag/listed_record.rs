use settings::Record;

use crate::screen::pages::records::look::RowShape;

#[derive(Debug, Clone, Copy)]
pub(crate) struct ListedRecord<'a> {
    pub(crate) source: &'a str,
    pub(crate) record: &'a Record,
    pub(crate) index: usize,
    pub(crate) shape: RowShape,
}

impl<'a> ListedRecord<'a> {
    pub(crate) fn new(
        source: &'a str,
        (index, record): (usize, &'a Record),
        shape: RowShape,
    ) -> Self {
        Self {
            source,
            record,
            index,
            shape,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn keeps_the_list_the_record_and_the_position() {
        let record = Record::new("a", "Title");
        let reference = ListedRecord::new("projects", (3, &record), RowShape::Tall);
        assert_eq!(reference.source, "projects");
        assert_eq!(reference.record.id(), "a");
        assert_eq!(reference.index, 3);
    }
}
