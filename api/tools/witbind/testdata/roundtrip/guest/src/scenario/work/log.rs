use crate::check::Outcome;
use crate::crowbar::extension::log::{self, Level};
use crate::fixture::decoration;

pub fn run() -> Outcome {
    for level in [Level::Debug, Level::Info, Level::Warn, Level::Error] {
        log::write(level, "message");
    }
    let lines: Vec<_> = decoration::TONES
        .into_iter()
        .map(|tone| (tone, "line".to_string()))
        .collect();
    log::status(&lines);
    Ok(())
}
