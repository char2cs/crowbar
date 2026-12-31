use std::rc::Rc;
use std::time::Duration;

use gpui::{AsyncApp, Context, WeakEntity};
use ui::Rotation;

use crate::sidebar::Sidebar;
use crate::sidebar::clock::Clock;

const SLIDE_WINDOW: Duration = Duration::from_millis(200);
const FRAME: Duration = Duration::from_millis(16);

fn next_wake(until_swap: Duration) -> Duration {
    if until_swap > Rotation::SWAP_EVERY.saturating_sub(SLIDE_WINDOW) {
        return FRAME;
    }
    until_swap
}

async fn pulse(
    this: WeakEntity<Sidebar>,
    cx: &mut AsyncApp,
    (clock, rotation): (Rc<dyn Clock>, Rotation),
) {
    let mut alive = true;
    while alive {
        let wait = next_wake(rotation.until_swap(clock.now()));
        cx.background_executor().timer(wait).await;
        alive = this.update(cx, |_, cx| cx.notify()).is_ok();
    }
}

impl Sidebar {
    pub(crate) fn start_subtitles(
        clock: &Rc<dyn Clock>,
        cx: &mut Context<'_, Self>,
    ) -> Rotation {
        let rotation = Rotation::new(clock.now());
        let clock = Rc::clone(clock);
        cx.spawn(async move |this, cx| pulse(this, cx, (clock, rotation)).await)
            .detach();
        rotation
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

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
        let epoch = Instant::now();
        let rotation = Rotation::new(epoch);
        for (elapsed, wake) in cases {
            let wait = next_wake(rotation.until_swap(epoch + elapsed));
            assert_eq!(wait, wake, "{elapsed:?}");
        }
    }
}
