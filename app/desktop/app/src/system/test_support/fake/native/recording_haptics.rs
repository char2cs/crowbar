use std::cell::Cell;

use crate::shell::ports::device::haptics::Haptics;

#[derive(Debug, Default)]
pub(crate) struct RecordingHaptics {
    ticks: Cell<usize>,
}

impl RecordingHaptics {
    pub(crate) fn ticks(&self) -> usize {
        self.ticks.get()
    }
}

impl Haptics for RecordingHaptics {
    fn tick(&self) {
        self.ticks.set(self.ticks.get() + 1);
    }
}
