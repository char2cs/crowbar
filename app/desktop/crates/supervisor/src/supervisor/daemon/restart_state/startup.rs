use crate::health::HaltDetail;

pub(crate) enum Startup {
    Ready(Option<u32>),
    Halted(HaltDetail),
    NeverHealthy,
    Exited(String),
    Stopped,
}
