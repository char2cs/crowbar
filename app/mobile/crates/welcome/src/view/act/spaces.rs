use gpui::Context;
use sheet::Phase;
use stage::{Track, Ways};

use crate::event::Event;
use crate::journey::stop_of;
use crate::layout::Layout;
use crate::parts::space::Space;
use crate::view::View;
use crate::view::act::swipe::Swipe;
use crate::view::ending::Ending;

const GIVE: f32 = 0.18;
const PHONE_WAY: f32 = 300.0;
const PAD_WAY: f32 = 520.0;
const LANDED: f32 = 1.0;

pub(crate) fn way(layout: Layout) -> f32 {
    if layout.is_phone() {
        return PHONE_WAY;
    }
    PAD_WAY
}

fn track(
    count: usize,
    way: f32,
) -> Track {
    let limits = (0.0, stop_of(count.saturating_sub(1)));
    Track {
        give: (GIVE, GIVE),
        ..Track::between(limits, Ways::alike(way))
    }
}

impl View {
    pub(in crate::view) fn arrived(
        &self,
        cx: &Context<'_, Self>,
    ) -> Option<Vec<Space>> {
        let connected = self.connected.as_ref()?;
        self.parts.spaces.arrived_from(&connected.host, cx)
    }

    pub(in crate::view) fn picked(
        &self,
        spaces: &[Space],
    ) -> usize {
        let target = self.picked.target();
        let at = spaces
            .iter()
            .enumerate()
            .position(|(at, _)| stop_of(at) >= target);
        at.unwrap_or(spaces.len().saturating_sub(1))
    }

    pub(in crate::view) fn swipe_spaces(
        &mut self,
        swipe: &Swipe,
        way: f32,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = Self::clock(cx);
        let count = self.arrived(cx).map_or(0, |spaces| spaces.len());
        match swipe.phase {
            Phase::Began => self.picked.hold(track(count, way), now),
            Phase::Moved => self.picked.follow(-swipe.travelled.x),
            Phase::Ended => self.picked.release(-swipe.speed.x, now, motion),
            Phase::Cancelled => self.picked.release(0.0, now, motion),
        }
    }

    pub(in crate::view) fn pick(
        &mut self,
        at: usize,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = Self::clock(cx);
        self.picked.go(stop_of(at), now, motion);
        cx.notify();
    }

    pub(in crate::view) fn land(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let spaces = self.arrived(cx).unwrap_or_default();
        let picked = spaces.get(self.picked(&spaces));
        let (Some(connected), Some(space)) = (&self.connected, picked) else {
            return;
        };
        if self.ending != Ending::Open {
            return;
        }
        let (now, motion) = Self::clock(cx);
        self.ending = Ending::Landing;
        self.journey.land.go(LANDED, now, motion);
        cx.emit(Event::Open {
            host: connected.host.clone(),
            space: space.id.clone(),
        });
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Frame;

    use super::*;
    use crate::view::test_support::opened::Opened;

    const SLOT: Frame = Frame {
        x: 22.0,
        y: 300.0,
        width: 44.0,
        height: 44.0,
    };

    #[gpui::test]
    fn one_swipe_is_one_space_and_the_ends_hold(cx: &mut TestAppContext) {
        const CASES: [(f32, &str); 5] = [
            (300.0, "Open Home"),
            (-300.0, "Open Work"),
            (-300.0, "Open Play"),
            (-300.0, "Open Play"),
            (300.0, "Open Work"),
        ];
        let mut opened = Opened::connected(&["Home", "Work", "Play"], cx);
        for (along, wanted) in CASES {
            opened.drag(Phase::Ended, along);
            assert_eq!(opened.label_of("open"), wanted, "{along}");
        }
        opened.press("space Play");
        opened.settle();
        assert_eq!(opened.label_of("open"), "Open Play", "a press picks it too");
    }

    fn opened_space(opened: &Opened<'_>) -> Vec<String> {
        let told = opened.events().into_iter();
        let spaces = told.filter_map(|event| match event {
            Event::Open { space, .. } => Some(space),
            _ => None,
        });
        spaces.collect()
    }

    #[gpui::test]
    fn the_app_is_open_only_when_the_computer_has_landed(cx: &mut TestAppContext) {
        let mut opened = Opened::connected(&["Home"], cx);
        opened.change(|view, cx| view.set_slot(SLOT, cx));
        opened.press("open");
        assert_eq!(opened_space(&opened), ["Home"]);
        assert!(!opened.events().contains(&Event::Closed), "it still flies");
        opened.settle();
        assert!(opened.events().contains(&Event::Closed));
    }

    #[gpui::test]
    fn with_less_motion_it_lands_at_once(cx: &mut TestAppContext) {
        let mut opened = Opened::connected(&["Home"], cx);
        opened.reduce_motion();
        opened.press("open");
        assert!(opened.events().contains(&Event::Closed));
    }
}
