mod calls;
mod constraints;
mod decorations;
mod errors;
mod events;
mod folders;
mod fs;
mod interop;
mod log;
mod migration;
mod net;
mod operations;
mod process;
mod secret;
mod settings;
mod spaces;
mod storage;
mod threads;
mod wasi;

use crate::check::Outcome;

pub const TRAP: &str = "trap";

type Scenario = (&'static str, fn() -> Outcome);

const SCENARIOS: &[Scenario] = &[
    ("calls", calls::run),
    ("constraints", constraints::run),
    ("decorations", decorations::run),
    ("errors", errors::run),
    ("events", events::run),
    ("folders", folders::run),
    ("fs", fs::run),
    ("interop", interop::run),
    ("log", log::run),
    ("migration", migration::run),
    ("net", net::run),
    ("operations", operations::run),
    ("process", process::run),
    ("secret", secret::run),
    ("settings", settings::run),
    ("spaces", spaces::run),
    ("storage", storage::run),
    ("threads", threads::run),
    ("wasi", wasi::run),
];

pub fn run(name: &str) -> Option<Outcome> {
    SCENARIOS
        .iter()
        .find(|(scenario, _)| *scenario == name)
        .map(|(_, run)| run())
}
