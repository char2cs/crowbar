mod access;
pub(crate) mod filming;
pub(crate) mod ink;

use std::time::Instant;

use gpui::Context;
use sheet::Request;

use crate::journey::pose::Pose;
use crate::layout::Layout;
use crate::view::View;
use crate::view::camera::ink::ink;
use crate::view::ending::Ending;

impl View {
    pub(in crate::view) fn follow_camera(
        &mut self,
        now: Instant,
        layout: Layout,
        cx: &mut Context<'_, Self>,
    ) {
        let wanted = self.wanted_camera(now, layout);
        if let Some(change) = self.filming.turn_to(wanted) {
            Self::show(change, cx);
        }
    }

    fn wanted_camera(
        &self,
        now: Instant,
        layout: Layout,
    ) -> Option<Request> {
        if self.filming.is_shut() || self.ending != Ending::Open {
            return None;
        }
        let may_ask = self.journey.has_arrived(now) && self.meeting.computer.is_none();
        let is_asked = may_ask || self.filming.was_asked();
        let pose = self.journey.pose(now);
        let shown = pose.camera_share() * pose.open;
        let is_seen = is_asked && shown > 0.0;
        is_seen.then(|| self.camera_at(layout, &pose))
    }

    fn camera_at(
        &self,
        layout: Layout,
        pose: &Pose,
    ) -> Request {
        let place = self.lens_place(layout, pose);
        Request::Camera {
            frame: place.frame,
            target: place.marks(pose.lock),
            corner: place.rounded(),
            ink: ink(pose.lock),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::TestAppContext;
    use sheet::Answer;

    use super::*;
    use crate::journey::step::Step;
    use crate::view::test_support::opened::Opened;

    #[gpui::test]
    fn permission_is_asked_when_the_page_has_come_and_not_before(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.settle();
        assert!(opened.cameras().is_empty(), "the first page asks nothing");
        opened.press("connect");
        opened.pass(Duration::from_millis(100));
        assert!(opened.cameras().is_empty(), "the page is still coming");
        opened.settle();
        let shown = opened.cameras();
        assert_eq!(shown.len(), 1, "{shown:?}");
        let Some(Request::Camera {
            frame,
            target,
            corner,
            ..
        }) = shown.first()
        else {
            panic!("no camera: {shown:?}");
        };
        assert_eq!((frame.x, frame.y), (16.0, 116.0));
        assert_eq!((frame.width, frame.height), (370.0, 404.0));
        assert_eq!((target.x, target.width), (83.0, 236.0));
        assert!((corner - 44.0).abs() < f32::EPSILON, "{corner}");
    }

    #[gpui::test]
    fn it_stops_when_the_app_leaves_and_comes_back_with_it(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        opened.answer(&Answer::Leave);
        assert_eq!(opened.cameras().last(), Some(&Request::CloseCamera));
        opened.answer(&Answer::Return);
        let last = opened.cameras().pop();
        assert!(matches!(last, Some(Request::Camera { .. })), "{last:?}");
    }

    #[gpui::test]
    fn it_stops_when_its_page_is_gone(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        for leaving in ["type", "back"] {
            opened.stand_at(Step::Scan);
            let last = opened.cameras().pop();
            assert!(matches!(last, Some(Request::Camera { .. })), "{last:?}");
            opened.press(leaving);
            opened.settle();
            assert_eq!(opened.cameras().last(), Some(&Request::CloseCamera));
        }
    }
}
