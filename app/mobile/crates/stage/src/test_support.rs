use std::time::{Duration, Instant};

use crate::page::Page;
use crate::page::room::Room;
use crate::page::sides::Sides;
use crate::scene::Scene;
use crate::scene::page_place::PagePlace;
use crate::slide::motion::Motion;
use crate::stage::moment::Moment;

pub(crate) const PHONE: f32 = 402.0;
pub(crate) const UPRIGHT: f32 = 834.0;
pub(crate) const ON_ITS_SIDE: f32 = 1210.0;
pub(crate) const LARGE: f32 = 1376.0;
pub(crate) const DUO: Room = Room {
    width: 466.0,
    sides: Sides {
        left: 0.0,
        right: 84.0,
    },
};
pub(crate) const SIDEWAYS: Room = Room {
    width: 874.0,
    sides: Sides {
        left: 59.0,
        right: 59.0,
    },
};
const LONG_ENOUGH: u64 = 5000;

pub(crate) fn start(room: impl Into<Room>) -> Moment {
    Moment {
        now: Instant::now(),
        room: room.into(),
        motion: Motion::Full,
    }
}

pub(crate) fn later(
    moment: Moment,
    milliseconds: u64,
) -> Moment {
    let now = moment.now + Duration::from_millis(milliseconds);
    Moment { now, ..moment }
}

pub(crate) fn at_rest(moment: Moment) -> Moment {
    later(moment, LONG_ENOUGH)
}

pub(crate) fn turned(
    moment: Moment,
    room: impl Into<Room>,
) -> Moment {
    let room = room.into();
    Moment { room, ..moment }
}

pub(crate) fn place(
    scene: &Scene,
    page: Page,
) -> PagePlace {
    let mut places = scene.pages.iter().copied();
    places.find(|place| place.page == page).unwrap()
}

pub(crate) fn from_left_to_right(scene: &Scene) -> Vec<Page> {
    let mut seen: Vec<_> = scene.visible().copied().collect();
    seen.sort_by(|one, other| one.x.total_cmp(&other.x));
    seen.into_iter().map(|place| place.page).collect()
}

fn apart(
    one: PagePlace,
    other: PagePlace,
) -> f32 {
    let left = (one.x - other.x).abs();
    let right = (one.x + one.width - other.x - other.width).abs();
    left.max(right).max((one.shade - other.shade).abs() * PHONE)
}

pub(crate) fn largest_jump(
    before: &Scene,
    after: &Scene,
) -> f32 {
    Page::ALL
        .map(|page| apart(place(before, page), place(after, page)))
        .into_iter()
        .fold(0.0, f32::max)
}

pub(crate) fn reduced(moment: Moment) -> Moment {
    let motion = Motion::Reduced;
    Moment { motion, ..moment }
}

pub(crate) fn each_with<One: Copy, Other: Copy + 'static, const COUNT: usize>(
    ones: impl IntoIterator<Item = One>,
    others: [Other; COUNT],
) -> impl Iterator<Item = (One, Other)> {
    ones.into_iter()
        .flat_map(move |one| others.map(move |other| (one, other)))
}
