mod contract;
mod store;
mod sys;
mod work;

use crate::check::Outcome;

pub const TRAP: &str = "trap";

type Scenario = (&'static str, fn() -> Outcome);

const SCENARIOS: &[Scenario] = &[
    ("calls", contract::calls::run),
    ("constraints", contract::constraints::run),
    ("decorations", contract::decorations::run),
    ("errors", work::errors::run),
    ("events", contract::events::run),
    ("folders", store::folders::run),
    ("fs", sys::fs::run),
    ("interop", contract::interop::run),
    ("log", work::log::run),
    ("migration", contract::migration::run),
    ("net", sys::net::run),
    ("operations", work::operations::run),
    ("process", work::process::run),
    ("secret", store::secret::run),
    ("settings", store::settings::run),
    ("spaces", store::spaces::run),
    ("storage", store::storage::run),
    ("threads", store::threads::run),
    ("wasi", sys::wasi::run),
];

pub fn run(name: &str) -> Option<Outcome> {
    SCENARIOS
        .iter()
        .find(|(scenario, _)| *scenario == name)
        .map(|(_, run)| run())
}
