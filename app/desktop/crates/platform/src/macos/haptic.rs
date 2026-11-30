use objc2_app_kit::{
    NSHapticFeedbackManager, NSHapticFeedbackPattern, NSHapticFeedbackPerformanceTime,
    NSHapticFeedbackPerformer as _,
};

pub fn alignment_tick() {
    NSHapticFeedbackManager::defaultPerformer().performFeedbackPattern_performanceTime(
        NSHapticFeedbackPattern::Alignment,
        NSHapticFeedbackPerformanceTime::Default,
    );
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_tick_is_performed_without_a_trackpad() {
        alignment_tick();
    }
}
