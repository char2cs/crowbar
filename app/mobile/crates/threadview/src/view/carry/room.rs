use sidebar::{DropMode, RowId};

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Room {
    Home,
    Above,
    Before(RowId),
    After(RowId),
    Into(RowId),
}

impl Room {
    pub(crate) fn of(
        row: RowId,
        mode: DropMode,
    ) -> Self {
        match mode {
            DropMode::Before => Self::Before(row),
            DropMode::After => Self::After(row),
            DropMode::Into => Self::Into(row),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_place_of_the_desktop_is_a_room_in_the_list() {
        let row = || RowId::from("a");
        let cases = [
            (DropMode::Before, Room::Before(row())),
            (DropMode::After, Room::After(row())),
            (DropMode::Into, Room::Into(row())),
        ];
        for (mode, room) in cases {
            assert_eq!(Room::of(row(), mode), room);
        }
    }
}
