use std::any::Any;
use std::collections::BTreeMap;
use std::rc::Rc;

use async_channel::Receiver;
use layout::IdeGesture;

use crate::shell::shell_view::drive::hosts::swipe::input::live_swipe::LiveSwipe;
use crate::shell::shell_view::drive::hosts::swipe::input::swipe_aim::SwipeAim;
use crate::shell::shell_view::drive::hosts::swipe::input::swipe_input::SwipeInput;
use crate::shell::shell_view::drive::hosts::swipe::motion::swipe_wire::SwipeWire;

const UNANSWERED_KEPT: usize = 8;

pub(crate) struct IdeSwipeDriver {
    pub(crate) wire: Rc<SwipeWire>,
    pub(crate) inputs: Receiver<SwipeInput>,
    pub(crate) gesture: IdeGesture,
    pub(super) aims: BTreeMap<u64, SwipeAim>,
    pub(crate) latest: u64,
    pub(crate) aimed: Option<u64>,
    pub(super) live: Option<LiveSwipe>,
    pub(crate) monitor: Option<Box<dyn Any>>,
}

impl Default for IdeSwipeDriver {
    fn default() -> Self {
        let (wire, inputs) = SwipeWire::open();
        Self {
            wire: Rc::new(wire),
            inputs,
            gesture: IdeGesture::default(),
            aims: BTreeMap::new(),
            latest: 0,
            aimed: None,
            live: None,
            monitor: None,
        }
    }
}

impl IdeSwipeDriver {
    pub(crate) fn aim(
        &mut self,
        serial: u64,
        aim: SwipeAim,
    ) {
        self.latest = serial;
        self.aims.insert(serial, aim);
        if self.aims.len() > UNANSWERED_KEPT {
            self.aims.pop_first();
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    fn aim_of(gesture: u64) -> SwipeAim {
        let group = PaneId::new("c").unwrap();
        SwipeAim { group, gesture }
    }

    #[test]
    fn only_the_latest_unanswered_gestures_are_remembered() {
        let mut driver = IdeSwipeDriver::default();
        (1..=20).for_each(|serial| driver.aim(serial, aim_of(serial)));
        assert_eq!(driver.latest, 20);
        let kept: Vec<u64> = driver.aims.keys().copied().collect();
        assert_eq!(kept, (13..=20).collect::<Vec<_>>());
    }
}
