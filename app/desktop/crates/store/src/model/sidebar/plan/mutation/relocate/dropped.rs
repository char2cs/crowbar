use sidebar::{ProjectId, Row};

pub(super) struct Dropped<'a> {
    pub(super) project: &'a ProjectId,
    pub(super) rows: &'a [Row],
    pub(super) row: &'a str,
}
