use std::time::Instant;

use gpui::{TestAppContext, px};
use ui::{Motion, Rotation};

use crate::look::turns::Turns;
use crate::look::{Look, PLAIN_REM};

pub(crate) fn look_at(
    scale: f32,
    cx: &mut TestAppContext,
) -> Look {
    cx.update(|cx| ui::init(cx).expect("ui installs"));
    let cx = cx.add_empty_window();
    cx.update(|window, cx| {
        window.set_rem_size(px(PLAIN_REM * scale));
        let now = Instant::now();
        let turns = Turns::new(Rotation::new(now), now, Motion::default());
        Look::of(window, cx, turns)
    })
}
