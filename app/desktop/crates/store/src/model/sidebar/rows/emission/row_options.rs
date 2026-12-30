use sidebar::{Activity, Row};

use crate::model::live::FolderRecord;

pub(crate) fn apply(
    row: &mut Row,
    folder: &FolderRecord,
) {
    let options = &folder.options;
    row.attention = options.attention;
    row.anchoring = options.anchoring;
    row.starts = options.starts;
    row.flow.clone_from(&options.flow);
    if folder.working {
        row.activity = Activity::Working;
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Attention, RowKind};

    use super::*;

    fn failing() -> FolderRecord {
        let mut folder = FolderRecord::default();
        folder.options.attention = Attention::Failed;
        folder
    }

    #[test]
    fn work_moves_the_icon_and_quiet_leaves_the_activity_alone() {
        let cases = [
            (false, Activity::Idle, Activity::Idle),
            (false, Activity::Working, Activity::Working),
            (true, Activity::Idle, Activity::Working),
        ];
        for (working, before, after) in cases {
            let mut folder = failing();
            folder.working = working;
            let mut row = Row::new("r", RowKind::Folder, 0, "r");
            row.activity = before;
            apply(&mut row, &folder);
            assert_eq!(
                (row.activity, row.attention),
                (after, Attention::Failed),
                "{working} {before:?}"
            );
        }
    }
}
