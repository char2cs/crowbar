use log::{LevelFilter, Log, Metadata, Record};

struct GpuiLog;

impl Log for GpuiLog {
    fn enabled(
        &self,
        _: &Metadata<'_>,
    ) -> bool {
        true
    }

    fn log(
        &self,
        record: &Record<'_>,
    ) {
        tracing::info!(
            "TOUCHLOG gpui {} {}: {}",
            record.level(),
            record.target(),
            record.args()
        );
    }

    fn flush(&self) {}
}

pub(super) fn hear() {
    let heard = log::set_logger(&GpuiLog);
    log::set_max_level(LevelFilter::Info);
    tracing::info!("TOUCHLOG gpui's log is heard: {}", heard.is_ok());
}
