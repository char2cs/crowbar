use sidebar::{Activity, Attention, Row, RowKind};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct Tally {
    pub(crate) threads: usize,
    pub(crate) activity: Activity,
    pub(crate) attention: Attention,
}

impl Tally {
    pub(crate) fn of(
        rows: &[Row],
        at: usize,
    ) -> Self {
        let depth = rows.get(at).map_or(0, |row| row.depth);
        let beneath = rows
            .iter()
            .skip(at + 1)
            .take_while(|row| row.depth > depth)
            .filter(|row| row.kind == RowKind::Chat);
        beneath.fold(Self::of_row(rows.get(at)), Self::with)
    }

    fn of_row(row: Option<&Row>) -> Self {
        Self {
            threads: 0,
            activity: row.map_or(Activity::Idle, |row| row.activity),
            attention: row.map_or(Attention::Unneeded, |row| row.attention),
        }
    }

    fn with(
        self,
        row: &Row,
    ) -> Self {
        Self {
            threads: self.threads + 1,
            activity: match (self.activity, row.activity) {
                (Activity::Idle, Activity::Idle) => Activity::Idle,
                _ => Activity::Working,
            },
            attention: match (self.attention, row.attention) {
                (Attention::Unneeded, Attention::Unneeded) => Attention::Unneeded,
                _ => Attention::Needed,
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn rows() -> Vec<Row> {
        let mut rows = vec![
            Row::new("repo", RowKind::Folder, 0, "crowbar"),
            Row::new("branch", RowKind::Folder, 1, "main"),
            Row::new("runs", RowKind::Chat, 2, "Sync"),
            Row::new("asks", RowKind::Chat, 3, "Release"),
            Row::new("alone", RowKind::Chat, 0, "Alone"),
        ];
        if let Some(row) = rows.get_mut(2) {
            row.activity = Activity::Working;
        }
        if let Some(row) = rows.get_mut(3) {
            row.attention = Attention::Needed;
        }
        rows
    }

    #[test]
    fn a_folder_counts_the_threads_at_any_depth_in_it() {
        const CASES: [(usize, usize, Activity, Attention); 4] = [
            (0, 2, Activity::Working, Attention::Needed),
            (1, 2, Activity::Working, Attention::Needed),
            (3, 0, Activity::Idle, Attention::Needed),
            (4, 0, Activity::Idle, Attention::Unneeded),
        ];
        for (at, threads, activity, attention) in CASES {
            let tally = Tally::of(&rows(), at);
            let told = (tally.threads, tally.activity, tally.attention);
            assert_eq!(told, (threads, activity, attention), "row {at}");
        }
    }
}
