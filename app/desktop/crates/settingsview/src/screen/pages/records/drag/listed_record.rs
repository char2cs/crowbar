use settings::{Column, Record};

use crate::screen::pages::records::look::RowShape;

#[derive(Debug, Clone, Copy)]
pub(crate) struct ListedRecord<'a> {
    pub(crate) source: &'a str,
    pub(crate) columns: &'a [Column],
    pub(crate) record: &'a Record,
    pub(crate) index: usize,
}

impl<'a> ListedRecord<'a> {
    pub(crate) fn new(
        (source, columns): (&'a str, &'a [Column]),
        (index, record): (usize, &'a Record),
    ) -> Self {
        Self {
            source,
            columns,
            record,
            index,
        }
    }

    pub(crate) fn shape(&self) -> RowShape {
        if self.columns.is_empty() {
            return RowShape::Tall;
        }
        RowShape::Columned
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn keeps_the_list_the_record_and_the_position() {
        let record = Record::new("a", "Title");
        let reference = ListedRecord::new(("projects", &[]), (3, &record));
        assert_eq!(reference.source, "projects");
        assert_eq!(reference.record.id(), "a");
        assert_eq!(reference.index, 3);
        assert_eq!(reference.shape(), RowShape::Tall);
    }
}
