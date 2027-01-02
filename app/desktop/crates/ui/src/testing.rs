#![cfg(any(test, feature = "test-support"))]

mod contrast;
mod keyboard_log;
mod menu_answers;
mod shadow_cut;
#[cfg(test)]
pub(crate) mod test_support;

pub use contrast::contrast_ratio;
pub use keyboard_log::keyboard_news;
pub use menu_answers::{Popped, answer_menus, entry_labelled};
pub use shadow_cut::shadow_cuts;

use gpui::{App, Bounds, Pixels, VisualTestContext};
use raw_window_handle::RawWindowHandle;

use crate::{FloatHost, FloatRegion};

impl FloatHost for () {
    fn cover(
        &self,
        _: RawWindowHandle,
        _: RawWindowHandle,
    ) {
    }

    fn wake(
        &self,
        _: RawWindowHandle,
    ) {
    }

    fn shape(
        &self,
        _: RawWindowHandle,
        _: &[FloatRegion],
        _: &[FloatRegion],
    ) {
    }
}

pub fn open_float_windows(cx: &mut App) {
    crate::install_float_host((), cx);
}

pub fn newest_window(owner: &mut VisualTestContext) -> VisualTestContext {
    owner.run_until_parked();
    let own = owner.update(|window, _| window.window_handle());
    let newest = owner
        .update(|_, cx| cx.windows())
        .into_iter()
        .max_by_key(|window| window.window_id().as_u64())
        .unwrap_or(own);
    VisualTestContext::from_window(newest, owner)
}

pub fn covered(window: &mut VisualTestContext) -> (bool, Vec<Bounds<Pixels>>) {
    window.run_until_parked();
    window.update(|window, cx| {
        let cover = crate::Cover::of(window, cx);
        let cover = cover.read(cx);
        (cover.whole(), cover.cards())
    })
}

#[cfg(test)]
mod tests {
    use gpui::{ParentElement as _, TestAppContext, div};

    use super::*;
    use crate::Portal;
    use crate::testing::test_support::floats::floated;
    use crate::testing::test_support::probe::open_floating;

    #[gpui::test]
    fn the_newest_window_is_the_owner_until_a_portal_opens_one(cx: &mut TestAppContext) {
        let mut owner = open_floating(cx, |_, _| div());
        let own = owner.update(|window, _| window.window_handle().window_id());
        let alone =
            newest_window(&mut owner).update(|window, _| window.window_handle().window_id());
        assert_eq!(alone, own);
        let mut floating =
            open_floating(cx, |_, _| div().child(Portal::here("p", |_, _| floated())));
        let mut top = newest_window(&mut floating);
        assert!(top.debug_bounds("floated").is_some());
    }
}
