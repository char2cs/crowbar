use gpui::{
    AnyElement, Div, FontWeight, IntoElement as _, ParentElement as _, Styled as _, div, px,
};
use ui::{Icon, IconName, LetterPose};

use crate::journey::pose::{Pose, faded};
use crate::journey::step::Step;
use crate::layout::lens_place::LensPlace;
use crate::view::View;
use crate::view::paint::easel::Easel;
use crate::view::paint::lens::CONNECT;
use crate::view::paint::lens::camera_marks::{camera_marks, ground};
use crate::view::paint::look::Look;
use crate::view::paint::page::welcome::letters::button_pose;
use crate::view::paint::part::wide_button::{TEXT, worded};
use crate::view::paint::part::words::note;

const CAMERA_ICON: f32 = 21.0;
const BESIDE_WORDS: f32 = 24.0;
const HOST_ICON: f32 = 28.0;
const PLUS_ICON: f32 = 26.0;
const HOST_GROUND: f32 = 0.12;
const SMALLER: (f32, f32) = (-0.0715, 1.0);
const SECOND_HALF: (f32, f32) = (2.0, -1.0);
const LAST_THIRD: (f32, f32) = (3.0, -2.0);
const WITH_THE_PAGES: (f32, f32) = (5.0, 0.0);
const PLUS_GOES: (f32, f32) = (-3.0, 1.0);

impl View {
    pub(super) fn faces(
        &self,
        easel: &Easel,
        look: &Look,
        place: &LensPlace,
    ) -> Vec<AnyElement> {
        let pose = &easel.pose;
        let faces = [
            connect_face(easel, look),
            self.camera_face(pose, place, look),
            corner_face(pose, look),
            host_face(pose, look),
            self.plus_face(pose, look),
        ];
        let seen = faces.into_iter().filter(|(share, _)| *share > 0.0);
        let round = px(place.rounded());
        let whole = |(share, face): (f32, Div)| {
            let face = face.absolute().inset_0().flex().items_center();
            let face = face.justify_center().rounded(round).opacity(share);
            face.into_any_element()
        };
        seen.map(whole).collect()
    }

    fn camera_face(
        &self,
        pose: &Pose,
        place: &LensPlace,
        look: &Look,
    ) -> (f32, Div) {
        let shown = pose.camera_share();
        let share = shown * faded(pose.open, WITH_THE_PAGES);
        let face = div().bg(ground());
        if self.filming.is_refused() {
            let words = self
                .camera_words()
                .map(|words| note(words, gpui::white(), look));
            let words = words.map(|words| words.px(px(BESIDE_WORDS)).text_center());
            return (share, face.children(words));
        }
        let side = place.marks(pose.lock).width.max(0.0);
        (share, face.child(camera_marks(side, pose.lock)))
    }

    fn plus_face(
        &self,
        pose: &Pose,
        look: &Look,
    ) -> (f32, Div) {
        let origin = self.parts.start.origin();
        let size = origin.map_or(PLUS_ICON, |from| from.width);
        let face = div().child(icon(IconName::Plus, size, look));
        (faded(pose.open, PLUS_GOES), face)
    }
}

fn icon(
    name: IconName,
    size: f32,
    look: &Look,
) -> Icon {
    Icon::new(name).size(px(size)).color(look.ink)
}

fn corner_face(
    pose: &Pose,
    look: &Look,
) -> (f32, Div) {
    let camera = icon(IconName::Camera, CAMERA_ICON, look);
    let share = faded(pose.corner_share(), SECOND_HALF);
    (share, div().bg(look.soft()).child(camera))
}

fn host_face(
    pose: &Pose,
    look: &Look,
) -> (f32, Div) {
    let size = faded(pose.land, SMALLER) * HOST_ICON;
    let ground = look.ink.opacity(HOST_GROUND * (1.0 - pose.land));
    let share = faded(pose.share_of(&[Step::Spaces]), SECOND_HALF);
    let host = icon(IconName::Desktop, size, look);
    (share, div().bg(ground).child(host))
}

fn connect_face(
    easel: &Easel,
    look: &Look,
) -> (f32, Div) {
    let share = easel.pose.share_of(&[Step::Welcome]);
    let pose = easel.entrance.map_or(LetterPose::REST, button_pose);
    let label = worded(CONNECT, look).opacity(faded(share, LAST_THIRD));
    let face = div()
        .top(px(pose.offset_y))
        .bg(look.accent.opacity(pose.alpha))
        .text_color(gpui::white().opacity(pose.alpha))
        .text_size(px(TEXT * look.scale))
        .font_weight(FontWeight::SEMIBOLD)
        .child(label);
    (share, face)
}

#[cfg(test)]
mod tests {
    use gradient::SpaceTheme;
    use ui::Theme;

    use super::*;

    fn pose(
        page: f32,
        after: Step,
    ) -> Pose {
        Pose {
            page,
            before: Step::Scan,
            after,
            lock: 0.0,
            open: 1.0,
            land: 0.0,
        }
    }

    #[test]
    fn the_corner_and_the_computer_come_in_the_second_half() {
        const CASES: [(f32, f32); 3] = [(1.25, 0.0), (1.75, 0.5), (1.999, 1.0)];
        let look = Look::of(Theme::default(), &SpaceTheme::default());
        for (page, wanted) in CASES {
            let corner = corner_face(&pose(page, Step::Address), &look).0;
            let host = host_face(&pose(page, Step::Spaces), &look).0;
            assert!((corner - wanted).abs() < 0.01, "{page}: {corner}");
            assert!((host - wanted).abs() < 0.01, "{page}: {host}");
        }
    }
}
