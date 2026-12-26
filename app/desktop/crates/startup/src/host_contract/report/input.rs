use crate::host_contract::report::halt_report::HaltReport;
use crate::host_contract::report::migration_step::MigrationStep;
use crate::host_contract::report::outage::Outage;

#[derive(Debug, Clone, PartialEq, Eq)]
#[non_exhaustive]
pub enum Input {
    Starting,
    Restarted,
    Migrating { step: Option<MigrationStep> },
    Ready,
    Halted(HaltReport),
    Unavailable(Outage),
}
