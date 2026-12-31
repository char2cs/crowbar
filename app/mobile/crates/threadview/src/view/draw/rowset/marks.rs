use std::time::Instant;

use sidebar::{DropHint, RemovalTray, RowId};

#[derive(Debug, Clone)]
pub(crate) struct Marks {
    pub(crate) level: u16,
    pub(crate) read: Option<(RowId, f32)>,
    pub(crate) entered: Option<(RowId, f32)>,
    pub(crate) lifted: Option<RowId>,
    pub(crate) hint: Option<DropHint>,
    pub(crate) tray: RemovalTray,
    pub(crate) now: Instant,
}

impl Marks {
    pub(crate) fn wash(
        &self,
        row: &RowId,
    ) -> f32 {
        let share = |mark: &Option<(RowId, f32)>| {
            let held = mark.as_ref().filter(|(held, _)| held == row);
            held.map_or(0.0, |(_, share)| *share)
        };
        share(&self.read).max(share(&self.entered))
    }

    pub(crate) fn drain(
        &self,
        row: &RowId,
    ) -> f32 {
        let hold = self.tray.get(row);
        hold.map_or(0.0, |hold| hold.drain(self.now, RemovalTray::DRAIN))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_open_thread_and_the_page_that_was_entered_are_marked() {
        const CASES: [(&str, f32); 3] = [("read", 1.0), ("entered", 0.4), ("other", 0.0)];
        let marks = Marks {
            level: 0,
            read: Some((RowId::from("read"), 1.0)),
            entered: Some((RowId::from("entered"), 0.4)),
            lifted: None,
            hint: None,
            tray: RemovalTray::default(),
            now: Instant::now(),
        };
        for (row, wanted) in CASES {
            let wash = marks.wash(&RowId::from(row));
            assert!((wash - wanted).abs() < f32::EPSILON, "{row}");
            assert!(marks.drain(&RowId::from(row)) <= 0.0);
        }
    }
}
