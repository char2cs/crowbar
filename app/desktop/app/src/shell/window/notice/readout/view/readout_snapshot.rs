use crate::shell::window::notice::readout::meter::frame_stats::FrameStats;
use crate::shell::window::notice::readout::meter::readout_net::ReadoutNet;
use crate::shell::window::notice::readout::view::readout_counts::ReadoutCounts;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct ReadoutSnapshot {
    pub(crate) build: String,
    pub(crate) net: ReadoutNet,
    pub(crate) reconnects: u32,
    pub(crate) frame: FrameStats,
    pub(crate) counts: ReadoutCounts,
}
