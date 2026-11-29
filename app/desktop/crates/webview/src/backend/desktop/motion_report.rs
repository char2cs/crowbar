use std::sync::Arc;

use platform::MotionPreference;

pub type MotionReport = Arc<dyn Fn(MotionPreference) + Send + Sync + 'static>;
