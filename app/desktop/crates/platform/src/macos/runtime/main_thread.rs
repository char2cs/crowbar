use dispatch2::DispatchQueue;
use objc2::MainThreadMarker;

pub fn on_main_thread(job: impl FnOnce() + Send + 'static) {
    if MainThreadMarker::new().is_some() {
        return job();
    }
    DispatchQueue::main().exec_async(job);
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc::{self, TryRecvError};

    use super::*;

    #[test]
    fn a_job_from_another_thread_never_runs_on_its_caller() {
        let (ran, runs) = mpsc::channel();
        on_main_thread(move || ran.send(()).unwrap_or_default());
        assert_eq!(runs.try_recv(), Err(TryRecvError::Empty), "queued");
    }
}
