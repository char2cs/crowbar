use std::time::Duration;

pub const HARD_STOP: Duration = Duration::from_secs(2);

pub async fn hard_stop() {
    tokio::time::sleep(HARD_STOP).await;
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test(start_paused = true)]
    async fn the_hard_stop_arrives_two_seconds_after_it_is_awaited() {
        let started = tokio::time::Instant::now();
        hard_stop().await;
        assert_eq!(started.elapsed(), HARD_STOP);
    }
}
