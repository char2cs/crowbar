use std::rc::Rc;
use std::time::{Duration, Instant, SystemTime};

use gpui::{Context, Task};

use crate::display::loading::flicker_spinner::spinner_clock;
use crate::display::loading::flicker_spinner::sprite::Sprite;
use crate::display::loading::flicker_spinner::sprites;

pub(crate) struct Playback {
    sprite: Option<Rc<Sprite>>,
    started: Instant,
    keeps_time: bool,
    step: Option<Task<()>>,
}

impl Playback {
    pub(crate) fn start(cx: &mut Context<'_, Self>) -> Self {
        Self {
            sprite: sprites::pick().map(Rc::new),
            started: spinner_clock::aligned_now(cx),
            keeps_time: false,
            step: None,
        }
    }

    pub(crate) fn named(
        name: &str,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let sprite = sprites::named(name).map(Rc::new);
        let cycle = sprite.as_ref().map_or_default(|sprite| sprite.cycle());
        let since = SystemTime::UNIX_EPOCH.elapsed().unwrap_or_default();
        let now = cx.background_executor().now();
        Self {
            sprite,
            started: now.checked_sub(into_cycle(since, cycle)).unwrap_or(now),
            keeps_time: true,
            step: None,
        }
    }

    pub(crate) fn frame(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Option<(Rc<Sprite>, usize)> {
        let sprite = Rc::clone(self.sprite.as_ref()?);
        let elapsed = cx.background_executor().now() - self.started;
        let (frame, left) = sprite.frame_at(elapsed);
        self.wake(left, cx);
        Some((sprite, frame))
    }

    fn wake(
        &mut self,
        left: Duration,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.keeps_time {
            return spinner_clock::wake(cx.entity_id(), cx);
        }
        if self.step.is_some() {
            return;
        }
        self.step = Some(cx.spawn(async move |playback, cx| {
            cx.background_executor().timer(left).await;
            playback.update(cx, Self::stepped).unwrap_or_default();
        }));
    }

    fn stepped(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.step = None;
        cx.notify();
    }
}

fn into_cycle(
    since: Duration,
    cycle: Duration,
) -> Duration {
    let into = since.as_nanos().checked_rem(cycle.as_nanos());
    into.and_then(|into| u64::try_from(into).ok())
        .map_or(Duration::ZERO, Duration::from_nanos)
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{AppContext as _, TestAppContext};

    use super::*;

    const JUST_BEFORE: Duration = Duration::from_millis(1);
    const STEP: Duration = Duration::from_millis(90);

    fn frame_of(
        playback: &gpui::Entity<Playback>,
        cx: &mut TestAppContext,
    ) -> usize {
        playback.update(cx, |playback, cx| {
            playback.frame(cx).map_or(0, |(_, frame)| frame)
        })
    }

    #[gpui::test]
    fn the_frame_advances_when_its_step_timer_fires(cx: &mut TestAppContext) {
        let playback = cx.new(Playback::start);
        let step = playback.update(cx, |playback, cx| {
            playback
                .frame(cx)
                .map(|(sprite, _)| sprite.frame_at(Duration::ZERO).1)
        });
        let step = step.expect("a sprite");
        assert_eq!(frame_of(&playback, cx), 0, "the first frame");
        cx.executor()
            .advance_clock(step.saturating_sub(JUST_BEFORE));
        assert_eq!(frame_of(&playback, cx), 0, "held until the step");
        cx.executor().advance_clock(JUST_BEFORE);
        assert_eq!(frame_of(&playback, cx), 1, "the next frame at the step");
    }

    #[test]
    fn a_time_of_day_is_as_far_into_a_cycle_as_it_is_past_its_start() {
        let cycle = Duration::from_millis(900);
        let cases = [(0, 0), (900, 0), (1000, 100), (86_400_000 + 450, 450)];
        for (wall, into) in cases {
            let found = into_cycle(Duration::from_millis(wall), cycle);
            assert_eq!(found, Duration::from_millis(into), "{wall}");
        }
    }

    #[gpui::test]
    fn a_named_sprite_steps_by_the_time_of_day(cx: &mut TestAppContext) {
        let wall = || {
            let since = SystemTime::UNIX_EPOCH.elapsed().expect("after 1970");
            let sprite = sprites::named("syncing").expect("a sprite");
            let into = into_cycle(since, sprite.cycle());
            sprite.frame_at(into).0
        };
        let before = wall();
        let playback = cx.new(|cx| Playback::named("syncing", cx));
        let first = frame_of(&playback, cx);
        assert!(first == before || first == wall(), "{first} {before}");
        cx.executor().advance_clock(STEP);
        assert_ne!(frame_of(&playback, cx), first, "it goes on by itself");
    }
}
