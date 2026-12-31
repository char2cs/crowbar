use gpui::Task;
use tokio::task::AbortHandle;

#[derive(Debug)]
pub(crate) struct Errand {
    pub(crate) work: AbortHandle,
    pub(crate) _answer: Task<()>,
}

impl Drop for Errand {
    fn drop(&mut self) {
        self.work.abort();
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn an_errand_that_is_forgotten_is_not_run_to_its_end() {
        let work = tokio::spawn(std::future::pending::<()>());
        let errand = Errand {
            work: work.abort_handle(),
            _answer: Task::ready(()),
        };
        drop(errand);
        assert!(work.await.is_err_and(|ended| ended.is_cancelled()));
    }
}
