use crate::check::{Outcome, check};
use crate::crowbar::extension::settings;

pub fn run() -> Outcome {
    check("settings.get", settings::get("k"), Some("{}".to_string()))?;
    check("settings.get-absent", settings::get("none"), None)
}
