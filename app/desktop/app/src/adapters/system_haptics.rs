use crate::shell::ports::haptics::Haptics;

#[derive(Debug, Clone, Copy, Default)]
pub(crate) struct SystemHaptics(());

// PLATFORM: macos trackpads are the only ones that tick.
#[cfg(target_os = "macos")]
fn alignment_tick() {
    platform::alignment_tick();
}

#[cfg(not(target_os = "macos"))]
fn alignment_tick() {}

impl Haptics for SystemHaptics {
    fn tick(&self) {
        alignment_tick();
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_tick_is_performed_without_a_trackpad() {
        SystemHaptics::default().tick();
    }
}
