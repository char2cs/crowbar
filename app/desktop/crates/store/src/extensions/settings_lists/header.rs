use settings::{Line, Record, RecordAction};

use crate::extensions::row::Row;
use crate::extensions::settings_lists::UNINSTALL;
use crate::extensions::settings_lists::overview::{identity, switch};

const BUNDLED: &str = "git";

pub(crate) fn header(row: &Row) -> Vec<Record> {
    let record = Record::new(row.id.as_str(), row.name.as_str()).line(Line::plain(identity(row)));
    let record = match row.unreviewed {
        true => record,
        false => record.flag(switch(row)),
    };
    let record = match row.update_waiting {
        true => record.update_waiting(Line::plain("Update waiting for review")),
        false => record,
    };
    vec![with_uninstall(record, row)]
}

fn with_uninstall(
    record: Record,
    row: &Row,
) -> Record {
    if row.id == BUNDLED {
        return record;
    }
    let uninstall = RecordAction::new(UNINSTALL, "trash", "Uninstall").labelled("Uninstall");
    match row.enabled() {
        true => record.action(uninstall.disabled()),
        false => record.action(uninstall),
    }
}
