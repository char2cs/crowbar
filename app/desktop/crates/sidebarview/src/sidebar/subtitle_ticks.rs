pub(crate) mod clock;

use std::rc::Rc;
use std::time::{Duration, Instant};

use crate::slot_look::Rotation;
use gpui::{AsyncApp, Context, WeakEntity};

use crate::sidebar::Sidebar;
use crate::sidebar::subtitle_ticks::clock::Clock;

const SWAP_EVERY: Duration = Duration::from_secs(4);
const SLIDE_WINDOW: Duration = Duration::from_millis(200);
const FRAME: Duration = Duration::from_millis(16);

fn next_wake(elapsed: Duration) -> Duration {
    let into = Duration::from_nanos(
        u64::try_from(elapsed.as_nanos() % SWAP_EVERY.as_nanos()).unwrap_or_default(),
    );
    if into < SLIDE_WINDOW {
        return FRAME;
    }
    SWAP_EVERY.saturating_sub(into)
}

async fn pulse(
    this: WeakEntity<Sidebar>,
    cx: &mut AsyncApp,
    (clock, epoch): (Rc<dyn Clock>, Instant),
) {
    let mut alive = true;
    while alive {
        let wait = next_wake(clock.now().saturating_duration_since(epoch));
        cx.background_executor().timer(wait).await;
        alive = this.update(cx, |_, cx| cx.notify()).is_ok();
    }
}

impl Sidebar {
    pub(crate) fn start_subtitles(
        clock: &Rc<dyn Clock>,
        cx: &mut Context<'_, Self>,
    ) -> Rotation {
        let epoch = clock.now();
        let clock = Rc::clone(clock);
        cx.spawn(async move |this, cx| pulse(this, cx, (clock, epoch)).await)
            .detach();
        Rotation::new(epoch)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn rows_wake_on_each_swap_and_every_frame_while_it_slides() {
        let ms = Duration::from_millis;
        let cases = [
            (ms(0), FRAME),
            (ms(199), FRAME),
            (ms(200), ms(3_800)),
            (ms(3_999), ms(1)),
            (ms(4_000), FRAME),
            (ms(4_100), FRAME),
            (ms(5_000), ms(3_000)),
        ];
        for (elapsed, wake) in cases {
            assert_eq!(next_wake(elapsed), wake, "{elapsed:?}");
        }
    }
}
